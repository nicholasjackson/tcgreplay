// cn merges class lists for the shadcn-svelte components in
// lib/components/ui: clsx joins them, tailwind-merge drops the Tailwind
// classes a later one overrides.
import { clsx } from 'clsx';
import { twMerge } from 'tailwind-merge';

export function cn(...inputs) {
  return twMerge(clsx(inputs));
}
