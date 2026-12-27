<template>
    <footer class="flex flex-wrap justify-center gap-x-5 gap-y-2 text-center text-note">
        <p class="w-full">This is a demo. Please don’t enter real data.</p>
        <a
            v-for="link in [
                { href: 'https://htrs.io/en/', label: 'htrs.io' },
                { href: 'https://htrs.io/en/imprint/', label: 'Imprint' },
                { href: 'https://htrs.io/en/privacy-policy/', label: 'Privacy' },
                { href: 'https://github.com/HTRSio/invoice-app-2026', label: 'GitHub' },
            ]"
            :key="link.href"
            :href="link.href"
            class="transition-colors hover:text-primary"
        >
            {{ link.label }}
        </a>
    </footer>
</template>
