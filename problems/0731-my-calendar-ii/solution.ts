class MyCalendarTwo {
  bookings: [number, number][];
  doubleBookings: [number, number][];
  constructor() {
    this.bookings = [];
    this.doubleBookings = [];
  }

  isDoubleBooked(start: number, end: number) {
    for (const [bookStart, bookEnd] of this.doubleBookings) {
      if (start < bookEnd && end > bookStart) {
        return true;
      }
    }

    return false;
  }

  recalculateDoubleBookings(start: number, end: number) {
    for (let i = 0; i < this.bookings.length; i++) {
      const [start1, end1] = this.bookings[i];
      const [start2, end2] = [start, end];

      if (start1 < end2 && start2 < end1) {
        const overlapStart = Math.max(start1, start2);
        const overlapEnd = Math.min(end1, end2);
        this.doubleBookings.push([overlapStart, overlapEnd]);
      }
    }
  }

  book(start: number, end: number): boolean {
    const doubleBooked = this.isDoubleBooked(start, end);
    if (doubleBooked) return false;

    this.recalculateDoubleBookings(start, end);
    this.bookings.push([start, end]);

    return true;
  }
}
