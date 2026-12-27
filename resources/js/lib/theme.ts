export function toggleTheme() {
    const { classList } = document.documentElement;
    const systemIsDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
    const isDark = classList.contains('dark') || (systemIsDark && !classList.contains('light'));
    const theme = isDark ? 'light' : 'dark';

    classList.remove('light', 'dark');
    classList.add(theme);

    // The server reads this cookie, so that the next page arrives in the right colors...
    document.cookie = `theme=${theme}; path=/; max-age=31536000; samesite=lax`;
}
