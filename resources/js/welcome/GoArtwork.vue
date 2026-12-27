<script setup lang="ts">
import { onBeforeUnmount, onMounted, useId, useTemplateRef } from 'vue';
import {
    BAR,
    DIVIDERS,
    FORK,
    HEIGHT,
    LANES,
    LINE,
    PALETTE,
    SHADES,
    SLABS,
    TILE,
    WIDTH,
    scrollOnHover,
} from './artwork';

const id = useId();
const grain = `${id}-grain`;
const shades = `${id}-front`;
const noise = `${id}-noise`;
const offsets = [-WIDTH, 0, WIDTH, WIDTH * 2];

const strip = useTemplateRef<SVGGElement>('strip');
let stopScrolling: (() => void) | undefined;

onMounted(() => {
    if (strip.value) stopScrolling = scrollOnHover(strip.value);
});

onBeforeUnmount(() => stopScrolling?.());
</script>

<template>
    <div class="absolute inset-0 overflow-hidden" :style="{ backgroundColor: PALETTE.field }">
        <div
            class="pointer-events-none absolute inset-0 bg-[radial-gradient(ellipse_at_52%_46%,rgba(255,255,245,0.09)_0%,rgba(36,40,18,0.22)_100%)]"
        />
        <svg
            xmlns="http://www.w3.org/2000/svg"
            aria-hidden="true"
            class="pointer-events-none absolute inset-0 z-10 overflow-hidden opacity-75 mix-blend-overlay"
            width="100%"
            height="100%"
            preserveAspectRatio="none"
        >
            <defs>
                <filter :id="noise">
                    <feTurbulence type="turbulence" baseFrequency="1" numOctaves="1" stitchTiles="stitch" />
                    <feColorMatrix type="matrix" values="0 0 0 0 0  0 0 0 0 0  0 0 0 0 0  0 0 0 0.8 0" />
                </filter>
            </defs>
            <rect width="100%" height="100%" :filter="`url(#${noise})`" />
        </svg>
        <svg
            aria-hidden="true"
            :viewBox="`0 0 ${WIDTH} ${HEIGHT}`"
            preserveAspectRatio="xMidYMid meet"
            class="absolute inset-y-0 left-1/2 aspect-[400/330] h-full -translate-x-1/2 overflow-visible"
        >
            <defs>
                <filter :id="grain" x="0" y="0" width="100%" height="100%" color-interpolation-filters="sRGB">
                    <feTurbulence
                        type="fractalNoise"
                        baseFrequency="0.9"
                        numOctaves="2"
                        stitchTiles="stitch"
                        result="turbulence"
                    />
                    <feColorMatrix
                        in="turbulence"
                        type="matrix"
                        values="0.33 0.33 0.33 0 0  0.33 0.33 0.33 0 0  0.33 0.33 0.33 0 0  0 0 0 0 1"
                        result="noise"
                    />
                    <feComposite
                        in="SourceGraphic"
                        in2="noise"
                        operator="arithmetic"
                        k1="0"
                        k2="1"
                        k3="0.6"
                        k4="-0.3"
                        result="speckled"
                    />
                    <feComposite in="speckled" in2="SourceGraphic" operator="in" />
                </filter>
                <linearGradient
                    v-for="shade in SHADES"
                    :id="`${shades}-${shade.tone}`"
                    :key="shade.tone"
                    x1="0"
                    y1="0"
                    x2="0"
                    y2="1"
                >
                    <stop offset="0" :stop-color="shade.from" />
                    <stop offset="1" :stop-color="shade.to" />
                </linearGradient>
            </defs>
            <g ref="strip">
                <g v-for="offset in offsets" :key="offset" :transform="`translate(${offset} 0)`">
                    <line
                        v-for="(y, index) in DIVIDERS"
                        :key="`divider-${y}`"
                        x1="0"
                        :x2="WIDTH"
                        :y1="y"
                        :y2="y"
                        :stroke="LINE.color"
                        :stroke-opacity="index === 0 || index === DIVIDERS.length - 1 ? LINE.major : LINE.minor"
                        stroke-width="1"
                        vector-effect="non-scaling-stroke"
                    />
                    <line
                        v-for="(wait, index) in TILE.waits"
                        :key="`wait-${index}`"
                        :x1="wait.from"
                        :x2="wait.to"
                        :y1="LANES[wait.lane]"
                        :y2="LANES[wait.lane]"
                        :stroke="PALETTE.faces[wait.tone].groove"
                        stroke-width="1.25"
                        :stroke-dasharray="wait.isDashed ? '3 2' : undefined"
                    />
                    <line
                        :x1="FORK.x"
                        :x2="FORK.x"
                        :y1="FORK.top"
                        :y2="FORK.bottom"
                        :stroke="PALETTE.faces.red.groove"
                        stroke-width="1.5"
                        stroke-dasharray="2 2"
                    />
                    <template v-for="(slab, index) in SLABS" :key="`slab-${index}`">
                        <g :filter="`url(#${grain})`">
                            <polygon :points="slab.side" :fill="slab.faces.side" />
                            <polygon :points="slab.top" :fill="slab.faces.top" />
                            <rect
                                :x="slab.x"
                                :y="slab.y"
                                :width="slab.width"
                                :height="BAR"
                                :fill="`url(#${shades}-${slab.tone})`"
                            />
                        </g>
                        <polyline
                            :points="slab.edge"
                            fill="none"
                            :stroke="slab.highlight"
                            stroke-opacity="0.5"
                            stroke-width="0.75"
                            stroke-linejoin="round"
                            stroke-linecap="round"
                        />
                    </template>
                </g>
            </g>
        </svg>
    </div>
</template>
