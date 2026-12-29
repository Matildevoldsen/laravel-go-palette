import { router } from '@inertiajs/react';
import { ArrowUpRight, Check, Download, Link2, Shapes, Shuffle } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Swatch } from '../components/Swatch';
import type { Colour } from '../components/Swatch';

interface Props {
    palette: { code: string; name: string; colours: Colour[] };
    next: string;
}

export default function Palette({ palette, next }: Props) {
    const [locked, setLocked] = useState<Set<number>>(() => new Set());
    const [plain, setPlain] = useState(false);
    const [busy, setBusy] = useState(false);
    const [feedback, setFeedback] = useState<{ source: string; message: string } | null>(null);
    const fixed = locked.size === palette.colours.length;

    function toggleLock(index: number) {
        setLocked((previous) => {
            const current = new Set(previous);
            if (current.has(index)) current.delete(index);
            else current.add(index);
            return current;
        });
    }

    function shuffle() {
        if (fixed || busy) return;
        const code = [...palette.code].map((digit, i) => (locked.has(i) ? digit : next)).join('');
        setFeedback(null);
        setBusy(true);
        router.get(
            '/p/' + code,
            {},
            {
                preserveScroll: true,
                preserveState: true,
                onFinish: () => setBusy(false),
            },
        );
    }

    useEffect(() => {
        function onKey(event: KeyboardEvent) {
            if (event.code !== 'Space' || event.repeat || event.altKey || event.ctrlKey || event.metaKey) return;
            if (event.target instanceof Element && event.target.closest('button, a, input')) return;
            event.preventDefault();
            shuffle();
        }
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    });

    useEffect(() => {
        if (feedback === null) return;
        const timer = window.setTimeout(() => setFeedback(null), 1700);
        return () => window.clearTimeout(timer);
    }, [feedback]);

    async function copy(value: string, source: string) {
        try {
            await navigator.clipboard.writeText(value);
            setFeedback({ source, message: source === 'link' ? 'Link copied' : value + ' copied' });
        } catch {
            setFeedback({ source: 'error', message: 'Copy failed. Allow clipboard access to try again.' });
        }
    }

    const linkCopied = feedback?.source === 'link';
    return (
        <main>
            <header>
                <div className="brand">
                    <img alt="" src="/icon.svg" />
                    Pigment
                </div>
                <a className="framework" href="https://laravel.com/go" target="_blank" rel="noreferrer">
                    Laravel Go <ArrowUpRight size={15} />
                </a>
            </header>
            <section>
                <div className="controls">
                    <h1>{palette.name}</h1>
                    <div className="buttons">
                        <button
                            type="button"
                            onClick={() => void copy(window.location.href, 'link')}
                            aria-label="Copy link"
                        >
                            {linkCopied ? <Check /> : <Link2 />}
                            <span>{linkCopied ? 'Copied' : 'Copy link'}</span>
                        </button>
                        <a href={'/p/' + palette.code + '/palette.css'} download>
                            <Download />
                            Export CSS
                        </a>
                        <button type="button" className="primary" disabled={fixed || busy} onClick={shuffle}>
                            <Shuffle />
                            Shuffle
                        </button>
                    </div>
                </div>
                <div className={plain ? 'deck plain' : 'deck'} aria-busy={busy}>
                    {palette.colours.map((colour, index) => (
                        <Swatch
                            key={index}
                            colour={colour}
                            index={index}
                            locked={locked.has(index)}
                            onLock={() => toggleLock(index)}
                            copied={feedback?.source === colour.hex}
                            onCopy={() => void copy(colour.hex, colour.hex)}
                        />
                    ))}
                </div>
                <footer>
                    <div aria-live="polite">
                        {feedback ? (
                            feedback.message
                        ) : fixed ? (
                            'Unlock a colour to shuffle.'
                        ) : (
                            <>
                                Click a colour to copy.
                                <span className="desktop">
                                    {' '}
                                    Press <kbd>Space</kbd> to shuffle.
                                </span>
                            </>
                        )}
                    </div>
                    <button type="button" aria-pressed={!plain} onClick={() => setPlain(!plain)}>
                        <Shapes size={17} />
                        Motifs
                        <span className="switch" />
                    </button>
                </footer>
            </section>
        </main>
    );
}
