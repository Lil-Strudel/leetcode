function rotateRight(head: ListNode | null, k: number): ListNode | null {
    if (!head || !head.next) return head;

    let len = 1;
    let tail = head;

    while (tail.next !== null) {
        tail = tail.next;
        len++;
    }

    const shift = k % len;
    if (shift === 0) return head;

    let newTail = head;
    for (let i = 0; i < len - shift - 1; i++) {
        newTail = newTail.next!;
    }

    const newHead = newTail.next;
    newTail.next = null; 
    tail.next = head;

    return newHead;
}
