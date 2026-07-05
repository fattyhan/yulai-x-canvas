export type CanvasColorTheme = "light" | "dark";
export type CanvasBackgroundMode = "dots" | "lines" | "blank";

export const canvasThemes = {
    light: {
        canvas: {
            background: "#fbf6ea",
            dot: "rgba(38,138,166,.28)",
            line: "rgba(47,151,166,.12)",
            selectionStroke: "#238aa5",
            selectionFill: "rgba(35,138,165,.10)",
        },
        node: {
            label: "#4d6f7c",
            fill: "#eef7ef",
            panel: "#fffdf7",
            stroke: "#bfe2df",
            activeStroke: "#238aa5",
            placeholder: "#7aa0a8",
            text: "#19384b",
            muted: "#5d7b86",
            faint: "#9abfc1",
        },
        toolbar: {
            panel: "rgba(255,253,247,.92)",
            border: "#bfe2df",
            item: "#4d6f7c",
            itemHover: "#e1f4f0",
            activeBg: "#d7f1ed",
            activeText: "#19384b",
        },
    },
    dark: {
        canvas: {
            background: "#142336",
            dot: "rgba(139,231,238,.24)",
            line: "rgba(157,240,182,.10)",
            selectionStroke: "#8be7ee",
            selectionFill: "rgba(139,231,238,.12)",
        },
        node: {
            label: "#c6dce6",
            fill: "#20364a",
            panel: "#182b3f",
            stroke: "#36576a",
            activeStroke: "#8be7ee",
            placeholder: "#82a9b8",
            text: "#f2fbff",
            muted: "#c6dce6",
            faint: "#6f92a3",
        },
        toolbar: {
            panel: "rgba(24,43,63,.92)",
            border: "#36576a",
            item: "#c6dce6",
            itemHover: "#20364a",
            activeBg: "#274a5f",
            activeText: "#f2fbff",
        },
    },
} as const;

export type CanvasTheme = (typeof canvasThemes)[CanvasColorTheme];
