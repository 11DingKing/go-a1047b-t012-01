package worker

import (
	"testing"
	"time"

	"arcticexpress/internal/domain"
)

// depositFixture seeds one voyage whose loading gate opens at gate, plus a
// qualified forwarder, and returns the fixture together with the gate instant.
func depositFixture(t *testing.T, gateOffset time.Duration) (*wfix, time.Time) {
	t.Helper()
	w := newWfix()
	gate := w.clk.Now().Add(gateOffset)
	w.seedVoyage("V1", 8, gate, gate.Add(200*time.Hour), gate.Add(210*time.Hour))
	w.seedForwarder("F1", true)
	return w, gate
}

// TestDepositReleaseFiresInsideThePreGateWindow covers the automatic release of
// unpaid slot reservations: once the loading gate is less than the release lead
// time away, a reservation that still has no deposit loses its slot.
func TestDepositReleaseFiresInsideThePreGateWindow(t *testing.T) {
	cases := []struct {
		name        string
		at          time.Duration // offset from the gate instant (negative = before gate)
		wantRelease int
	}{
		{"73h before the gate", -73 * time.Hour, 0},
		{"exactly at the release threshold", -72 * time.Hour, 1},
		{"71h before the gate", -71 * time.Hour, 1},
		{"24h before the gate", -24 * time.Hour, 1},
		{"at the gate instant", 0, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w, gate := depositFixture(t, 500*time.Hour)
			b, err := w.booking.CreateBooking("V1", "F1", domain.CargoPowerBattery, 1, true, w.clk.Now())
			if err != nil {
				t.Fatalf("create booking: %v", err)
			}
			if b.Status != domain.BookingPending {
				t.Fatalf("booking status = %s, want pending", b.Status)
			}

			w.clk.Set(gate.Add(tc.at))
			got := w.wk.TickDepositRelease()
			if got != tc.wantRelease {
				t.Fatalf("released %d bookings, want %d (clock %s, gate %s)",
					got, tc.wantRelease, w.clk.Now().Format(time.RFC3339), gate.Format(time.RFC3339))
			}

			wantStatus := domain.BookingPending
			if tc.wantRelease > 0 {
				wantStatus = domain.BookingReleased
			}
			if b.Status != wantStatus {
				t.Fatalf("booking status = %s, want %s", b.Status, wantStatus)
			}
		})
	}
}

// TestDepositReleaseKeepsPaidBookingsAndPromotesWaitlist covers what the release
// sweep must and must not touch: a reservation whose deposit already cleared
// keeps its slot, and the capacity freed by the released ones goes to the
// earliest waitlisted reservation.
func TestDepositReleaseKeepsPaidBookingsAndPromotesWaitlist(t *testing.T) {
	w := newWfix()
	gate := w.clk.Now().Add(500 * time.Hour)
	// Capacity 2 -> oversell limit 3 slots.
	w.seedVoyage("V1", 2, gate, gate.Add(200*time.Hour), gate.Add(210*time.Hour))
	w.seedForwarder("F1", true)

	base := w.clk.Now()
	b1, _ := w.booking.CreateBooking("V1", "F1", domain.CargoPowerBattery, 1, true, base.Add(1*time.Minute))
	b2, _ := w.booking.CreateBooking("V1", "F1", domain.CargoPowerBattery, 1, true, base.Add(2*time.Minute))
	b3, _ := w.booking.CreateBooking("V1", "F1", domain.CargoPowerBattery, 1, true, base.Add(3*time.Minute))
	b4, _ := w.booking.CreateBooking("V1", "F1", domain.CargoPowerBattery, 1, true, base.Add(4*time.Minute))
	if b4.Status != domain.BookingWaitlist {
		t.Fatalf("b4 status = %s, want waitlist (capacity full)", b4.Status)
	}
	if err := w.booking.PayDeposit(b3.ID); err != nil {
		t.Fatalf("pay deposit: %v", err)
	}

	w.clk.Set(gate.Add(-1 * time.Hour))
	released := w.wk.TickDepositRelease()
	if released != 2 {
		t.Fatalf("released %d bookings, want 2 (the two unpaid ones)", released)
	}
	if b1.Status != domain.BookingReleased || b2.Status != domain.BookingReleased {
		t.Fatalf("unpaid bookings not released: b1=%s b2=%s", b1.Status, b2.Status)
	}
	if b3.Status != domain.BookingDepositPaid {
		t.Fatalf("paid booking status = %s, want deposit_paid (it must keep its slot)", b3.Status)
	}
	if !b4.HoldsSlot() {
		t.Fatalf("waitlisted booking status = %s, want it promoted into the freed capacity", b4.Status)
	}
}

// TestDepositReleaseIsIdempotentAndSkipsClosedVoyages pins the negative cases:
// a second sweep releases nothing more, and a closed voyage is left alone.
func TestDepositReleaseIsIdempotentAndSkipsClosedVoyages(t *testing.T) {
	w, gate := depositFixture(t, 500*time.Hour)
	b, _ := w.booking.CreateBooking("V1", "F1", domain.CargoPowerBattery, 1, true, w.clk.Now())

	w.clk.Set(gate.Add(-1 * time.Hour))
	if got := w.wk.TickDepositRelease(); got != 1 {
		t.Fatalf("first sweep released %d, want 1", got)
	}
	if got := w.wk.TickDepositRelease(); got != 0 {
		t.Fatalf("second sweep released %d, want 0", got)
	}
	if b.Status != domain.BookingReleased {
		t.Fatalf("booking status = %s, want released", b.Status)
	}

	// A closed voyage is skipped entirely.
	w2, gate2 := depositFixture(t, 500*time.Hour)
	b2, _ := w2.booking.CreateBooking("V1", "F1", domain.CargoPowerBattery, 1, true, w2.clk.Now())
	w2.st.Lock()
	w2.st.Voyages["V1"].Status = domain.VoyageClosed
	w2.st.Unlock()
	w2.clk.Set(gate2.Add(-1 * time.Hour))
	if got := w2.wk.TickDepositRelease(); got != 0 {
		t.Fatalf("closed voyage sweep released %d, want 0", got)
	}
	if b2.Status != domain.BookingPending {
		t.Fatalf("booking on closed voyage status = %s, want pending", b2.Status)
	}
}
