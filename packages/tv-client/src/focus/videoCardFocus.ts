import type { FocusEvent, MouseEvent } from 'react';

export const videoCardFocus = {
  onFocus: (event: FocusEvent<HTMLButtonElement>) => { event.currentTarget.dataset.tvFocused = 'true'; },
  onBlur: (event: FocusEvent<HTMLButtonElement>) => { delete event.currentTarget.dataset.tvFocused; },
  onMouseEnter: (event: MouseEvent<HTMLButtonElement>) => { event.currentTarget.dataset.tvHovered = 'true'; },
  onMouseLeave: (event: MouseEvent<HTMLButtonElement>) => { delete event.currentTarget.dataset.tvHovered; },
};
