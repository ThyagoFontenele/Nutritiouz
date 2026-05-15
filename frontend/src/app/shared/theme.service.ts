import { DOCUMENT } from '@angular/common';
import { Injectable, computed, effect, inject, signal } from '@angular/core';

export type ThemeMode = 'light' | 'dark' | 'auto';

const STORAGE_KEY = 'theme-preference';
const DARK_MEDIA_QUERY = '(prefers-color-scheme: dark)';

@Injectable({
  providedIn: 'root'
})
export class ThemeService {
  private readonly document = inject(DOCUMENT);

  readonly #theme = signal<ThemeMode>(this.readInitialMode());
  readonly #systemPrefersDark = signal<boolean>(this.readSystemPrefersDark());

  readonly theme = computed(() => this.#theme());
  readonly effectiveTheme = computed<'light' | 'dark'>(() => {
    const mode = this.#theme();
    if (mode === 'auto') {
      return this.#systemPrefersDark() ? 'dark' : 'light';
    }
    return mode;
  });

  constructor() {
    this.watchSystemPreference();

    effect(() => {
      const mode = this.#theme();
      const effective = this.effectiveTheme();
      const root = this.document.documentElement;

      root.dataset['theme'] = mode;
      root.classList.toggle('dark', effective === 'dark');

      try {
        this.document.defaultView?.localStorage.setItem(STORAGE_KEY, mode);
      } catch {
        // localStorage may be unavailable (private mode, SSR); ignore.
      }
    });
  }

  setTheme(mode: ThemeMode): void {
    this.#theme.set(mode);
  }

  private readInitialMode(): ThemeMode {
    try {
      const stored = this.document.defaultView?.localStorage.getItem(STORAGE_KEY);
      if (stored === 'light' || stored === 'dark' || stored === 'auto') {
        return stored;
      }
    } catch {
      // ignore
    }
    return 'auto';
  }

  private readSystemPrefersDark(): boolean {
    return this.document.defaultView?.matchMedia(DARK_MEDIA_QUERY).matches ?? false;
  }

  private watchSystemPreference(): void {
    const mediaQuery = this.document.defaultView?.matchMedia(DARK_MEDIA_QUERY);
    if (!mediaQuery) {
      return;
    }
    mediaQuery.addEventListener('change', event => {
      this.#systemPrefersDark.set(event.matches);
    });
  }
}
