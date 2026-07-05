import type { ThemeConfig } from "antd";
import { theme as antdTheme } from "antd";

const watercolor = {
    light: {
        primary: "#238aa5",
        primaryHover: "#16728a",
        primaryText: "#ffffff",
        menuBg: "#e8f8f5",
        menuText: "#15394d",
        selectActiveBg: "#edf9f7",
        selectSelectedBg: "#d9f2ef",
        selectText: "#15394d",
        tableSelectedBg: "rgba(35, 138, 165, 0.08)",
        tableSelectedHoverBg: "rgba(35, 138, 165, 0.13)",
    },
    dark: {
        primary: "#8be7ee",
        primaryHover: "#b9f5ed",
        primaryText: "#123143",
        menuBg: "#1d3a4d",
        menuText: "#ecfbff",
        selectActiveBg: "#1d3a4d",
        selectSelectedBg: "#26495c",
        selectText: "#ecfbff",
        tableSelectedBg: "rgba(139, 231, 238, 0.12)",
        tableSelectedHoverBg: "rgba(139, 231, 238, 0.18)",
    },
};

export function getAntThemeConfig(dark: boolean): ThemeConfig {
    const color = dark ? watercolor.dark : watercolor.light;

    return {
        algorithm: dark ? antdTheme.darkAlgorithm : antdTheme.defaultAlgorithm,
        cssVar: { key: dark ? "infinite-canvas-dark" : "infinite-canvas-light" },
        token: {
            colorPrimary: color.primary,
            colorInfo: color.primary,
            colorLink: color.primary,
            colorLinkHover: color.primaryHover,
            colorLinkActive: color.primary,
            colorTextLightSolid: color.primaryText,
            colorBgLayout: dark ? "#132335" : "#fbf7ec",
            colorBgContainer: dark ? "#182b3f" : "#fffdf7",
            colorBgElevated: dark ? "#1c3146" : "#fffefa",
            colorBorder: dark ? "#36576a" : "#bfe2df",
            colorFillSecondary: dark ? "rgba(139, 231, 238, 0.12)" : "rgba(126, 216, 187, 0.16)",
            borderRadius: 8,
        },
        components: {
            Button: {
                primaryShadow: "none",
            },
            Menu: {
                itemActiveBg: color.menuBg,
                itemHoverBg: color.menuBg,
                itemSelectedBg: color.menuBg,
                itemSelectedColor: color.menuText,
                darkItemHoverBg: watercolor.dark.menuBg,
                darkItemSelectedBg: watercolor.dark.menuBg,
                darkItemSelectedColor: watercolor.dark.menuText,
            },
            Select: {
                optionActiveBg: color.selectActiveBg,
                optionSelectedBg: color.selectSelectedBg,
                optionSelectedColor: color.selectText,
            },
            Table: {
                rowSelectedBg: color.tableSelectedBg,
                rowSelectedHoverBg: color.tableSelectedHoverBg,
            },
        },
    };
}
