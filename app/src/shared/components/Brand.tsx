import type { ReactElement } from "react";

/* Same geometry as docs/brand/*.svg and public/favicon.svg: change them together.
   The letter takes currentColor and the bar takes --clay, so both follow the theme. */
const LETTER = "M4 55 30 9H42L46.1 26.3 30.1 33.7 18 55ZM50.4 44.1 53 55H39.5L38.2 49.7Z";
const CLIMB = "M62 23.4V34.4L24.2 51.8 32.6 36.9Z";
const GON =
    "M96.1 55.8Q82.9 55.8 76.2 49.9Q69.6 44 69.6 31.9Q69.6 24 73 18.7Q76.5 13.4 82.9 10.8Q89.4 8.1 98.6 8.1Q104.2 8.1 109 9.2Q113.8 10.3 117.5 12.4Q121.1 14.5 123.1 17.8Q125.1 21 125.1 25.4L112.3 25.4Q112.3 23.5 111.2 22.1Q110.2 20.7 108.3 19.8Q106.4 18.9 104.1 18.5Q101.7 18 99.1 18Q95.3 18 92.4 18.8Q89.4 19.7 87.3 21.3Q85.2 22.9 84.2 25.3Q83.1 27.8 83.1 30.9L83.1 32.9Q83.1 37.4 84.8 40.3Q86.6 43.1 90 44.5Q93.4 45.9 98.2 45.9Q102.5 45.9 105.6 45Q108.8 44.1 110.5 42.5Q112.3 40.8 112.3 38.4L112.3 38L97.2 38L97.2 29.4L125.2 29.4L125.2 55L117.5 55L116.2 49.7Q113.8 51.8 110.8 53.1Q107.7 54.5 104.1 55.1Q100.4 55.8 96.1 55.8ZM163.7 55.8Q154.9 55.8 148.5 53Q142.1 50.2 138.6 44.9Q135.2 39.6 135.2 31.9Q135.2 24.3 138.6 19Q142.1 13.6 148.5 10.9Q154.9 8.1 163.7 8.1Q172.6 8.1 179 10.9Q185.4 13.6 188.8 19Q192.3 24.3 192.3 31.9Q192.3 39.6 188.8 44.9Q185.4 50.2 179 53Q172.6 55.8 163.7 55.8ZM163.7 45.9Q167.1 45.9 169.9 45Q172.6 44.1 174.6 42.5Q176.6 40.8 177.6 38.4Q178.7 36 178.7 32.9L178.7 30.9Q178.7 27.9 177.6 25.5Q176.6 23.1 174.6 21.4Q172.6 19.7 169.9 18.9Q167.1 18 163.7 18Q160.3 18 157.6 18.9Q154.8 19.7 152.8 21.4Q150.8 23.1 149.8 25.5Q148.8 27.9 148.8 30.9L148.8 32.9Q148.8 36 149.8 38.4Q150.8 40.8 152.8 42.5Q154.8 44.1 157.6 45Q160.3 45.9 163.7 45.9ZM202.8 55L202.8 8.9L214.5 8.9L236.4 30.4Q237 30.9 237.9 31.9Q238.8 32.9 239.8 33.9Q240.7 34.9 241.4 35.6L241.9 35.6Q241.9 34.3 241.8 32.6Q241.8 30.9 241.8 29.7L241.8 8.9L254.3 8.9L254.3 55L242.6 55L220.9 33.5Q219.5 32.2 218 30.7Q216.5 29.1 215.6 28.1L215.1 28.1Q215.1 29.1 215.1 30.8Q215.2 32.5 215.2 34.3L215.2 55Z";

/** The Agon alpha on its own. Decorative: pair it with visible or accessible text. */
export const BrandMark = ({ className }: { className?: string }): ReactElement => (
    <svg
        className={`brand-mark${className !== undefined ? ` ${className}` : ""}`}
        viewBox="4 9 58 46"
        aria-hidden="true"
        focusable="false"
    >
        <path fill="currentColor" d={LETTER} />
        <path className="brand-mark__climb" d={CLIMB} />
    </svg>
);

/** The full name, with the mark as its A. */
export const Wordmark = ({ className }: { className?: string }): ReactElement => (
    <svg
        className={`brand-wordmark${className !== undefined ? ` ${className}` : ""}`}
        viewBox="4 8 251 48"
        role="img"
        aria-label="Agon"
        focusable="false"
    >
        <path fill="currentColor" d={`${LETTER}${GON}`} />
        <path className="brand-mark__climb" d={CLIMB} />
    </svg>
);
