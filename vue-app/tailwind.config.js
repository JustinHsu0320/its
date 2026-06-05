/** @type {import('tailwindcss').Config} */
//
// OSS 技師端 App — 設計 token 取自 its/app-redesign（品牌藍 #0081ff + 行動端狀態色）。
// 與 its/vue-console 同一套 token 名稱，維持前後台一致。
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        primary: '#0081ff',
        primaryemphasis: '#0066d6',
        lightprimary: '#eef6ff',
        brand: { 50: '#eef6ff', 100: '#d6e9ff', 300: '#7bbcff', 400: '#3b9bff', 500: '#0081ff', 600: '#0066d6', 700: '#0058b0' },
        info: '#4f7bff', lightinfo: '#eef2ff',
        success: '#16a36a', lightsuccess: '#e7f7ef',
        warning: '#f08a24', lightwarning: '#fdf1e3',
        error: '#e5484d', lighterror: '#fdeced',
        teal: '#0ea5a5', lightteal: '#e4f6f6',
        purple: '#8b5cf6', lightpurple: '#f1ecfe',
        ink: { 900: '#0d1b2a', 700: '#2b3a4b', 500: '#5b6b7b', 400: '#8190a0', 300: '#aab6c2' },
        dark: '#0d1b2a',
        bodytext: '#5b6b7b',
        muted: '#f4f6f9',
        line: '#e7ecf2',
        line2: '#eef1f5',
        border: '#e7ecf2',
      },
      fontFamily: {
        sans: ['"Noto Sans TC"', '-apple-system', 'BlinkMacSystemFont', '"PingFang TC"', '"Microsoft JhengHei"', 'sans-serif'],
      },
      maxWidth: {
        // 6.7 吋手機螢幕的邏輯寬度（iPhone 15 Pro Max ≈ 430pt）；Web 置中時的框寬上限
        phone: '430px',
      },
      boxShadow: {
        card: '0 1px 2px rgba(16,40,70,.06), 0 2px 8px rgba(16,40,70,.05)',
        up: '0 -2px 16px rgba(16,40,70,.08)',
        soft: '0 4px 16px rgba(16,40,70,.10)',
      },
      borderRadius: { sm2: '8px', md2: '12px', lg2: '16px', xl2: '22px' },
    },
  },
  plugins: [],
}
