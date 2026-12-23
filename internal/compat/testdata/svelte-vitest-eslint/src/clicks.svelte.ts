export const clicks = $state({ count: 0 });

export function bump(): void {
  clicks.count += 1;
}
