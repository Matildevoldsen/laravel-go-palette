function Flower() {
    return (
        <>
            {Array.from({ length: 10 }, (_, i) => (
                <ellipse key={i} cx="100" cy="54" rx="24" ry="49" transform={'rotate(' + i * 36 + ' 100 100)'} />
            ))}
            <circle cx="100" cy="100" r="26" fill="var(--colour)" />
        </>
    );
}

function Arches() {
    return (
        <>
            {[18, 41, 64, 87].map((r) => (
                <path
                    key={r}
                    d={`M${100 - r} 179V104a${r} ${r} 0 0 1 ${r * 2} 0v75`}
                    stroke="currentColor"
                    strokeWidth="14"
                    fill="none"
                />
            ))}
        </>
    );
}

function Burst() {
    return (
        <>
            {Array.from({ length: 18 }, (_, i) => (
                <path key={i} d="M93 55 92 2h16l-1 53z" transform={'rotate(' + i * 20 + ' 100 100)'} />
            ))}
            <circle cx="100" cy="100" r="49" />
            <circle cx="100" cy="100" r="24" fill="var(--colour)" />
        </>
    );
}

function Swell() {
    return (
        <>
            {Array.from({ length: 5 }, (_, i) => (
                <path
                    key={i}
                    transform={'translate(0 ' + i * 30 + ')'}
                    d="M8 43q23-27 46-10t46 0 46 0 46-10v19q-23 27-46 10t-46 0-46 0T8 62z"
                />
            ))}
        </>
    );
}

function Pinwheel() {
    return (
        <>
            {[0, 90, 180, 270].map((angle) => (
                <path
                    key={angle}
                    d="M100 100V5h45a50 50 0 0 1-45 95Z"
                    transform={'rotate(' + angle + ' 100 100)'}
                />
            ))}
        </>
    );
}

const shapes = [Flower, Arches, Burst, Swell, Pinwheel];

export function Motif({ index }: { index: number }) {
    const Shape = shapes[index];
    return (
        <svg aria-hidden="true" className="motif" viewBox="0 0 200 200" fill="currentColor">
            <Shape />
        </svg>
    );
}
