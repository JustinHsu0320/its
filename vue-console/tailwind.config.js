/** @type {import('tailwindcss').Config} */
//
// OSS 維修管理後台 — 設計 token 取自 its/admin-redesign（品牌藍 #0081ff，與技師端一致）。
// 沿用 set-usc/vue 的「token 名稱」(primary / lightprimary / bodytext …)，
// 讓自 set-usc 複用的元件（DataTable / Pagination / 版面外框）自動換上 OSS 配色。
export default {
  content: [
    './index.html',
    './src/**/*.{vue,js,ts,jsx,tsx}',
  ],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        // ── 主色：品牌藍（admin-redesign --brand-500 #0081ff）──
        primary: '#0081ff',
        primaryemphasis: '#0066d6',   // hover / active（--brand-600）
        lightprimary: '#eef6ff',      // --brand-50
        brand: {
          50: '#eef6ff', 100: '#d6e9ff', 400: '#3b9bff',
          500: '#0081ff', 600: '#0066d6', 700: '#0058b0',
        },
        // ── 次要：暖橘（語意點綴）──
        secondary: '#f08a24',
        secondaryemphasis: '#d9760f',
        lightsecondary: '#fdf1e3',
        // ── 語意色（對齊 admin-redesign 狀態色票）──
        info: '#4f7bff',     lightinfo: '#eef2ff',
        success: '#16a36a',  lightsuccess: '#e7f7ef',
        warning: '#f08a24',  lightwarning: '#fdf1e3',
        error: '#e5484d',    lighterror: '#fdeced',
        teal: '#0ea5a5',     lightteal: '#e4f6f6',
        purple: '#8b5cf6',   lightpurple: '#f1ecfe',
        // ── 中性 / 結構（--ink-* / --line / --bg）──
        dark: '#0d1b2a',
        darkgray: '#1c2c3e',
        darkborder: '#2b3a4b',
        bodytext: '#5b6b7b',
        muted: '#f4f6fa',
        border: '#e7ecf2',
      },
      fontFamily: {
        sans: ['"Noto Sans TC"', '-apple-system', 'BlinkMacSystemFont', '"PingFang TC"', '"Microsoft JhengHei"', 'sans-serif'],
      },
      boxShadow: {
        card: '0 1px 2px rgba(16,40,70,.05), 0 2px 8px rgba(16,40,70,.04)',
        cardhover: '0 6px 24px rgba(16,40,70,.12)',
        dropdown: '0 8px 24px -4px rgba(16,40,70,.14)',
      },
    },
  },
  plugins: [],
}
