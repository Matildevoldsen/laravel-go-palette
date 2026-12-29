import { Check, Copy, LockKeyhole, LockKeyholeOpen } from 'lucide-react';
import type { CSSProperties } from 'react';
import { Motif } from './Motif';

export interface Colour {
    name: string;
    hex: string;
}

interface Props {
    colour: Colour;
    index: number;
    locked: boolean;
    copied: boolean;
    onCopy: () => void;
    onLock: () => void;
}

export function Swatch({ colour, index, locked, copied, onCopy, onLock }: Props) {
    const Lock = locked ? LockKeyhole : LockKeyholeOpen;
    const Icon = copied ? Check : Copy;
    return (
        <article className="swatch" style={{ '--colour': colour.hex } as CSSProperties}>
            <button
                type="button"
                className="copy"
                aria-label={'Copy ' + colour.name + ' ' + colour.hex}
                onClick={onCopy}
            >
                <span className="paper">
                    <Motif index={index} />
                </span>
                <span className="description">
                    <span>
                        <strong>{colour.name}</strong>
                        <span className="hex">{copied ? 'Copied!' : colour.hex}</span>
                    </span>
                    <Icon aria-hidden="true" size={17} />
                </span>
            </button>
            <button
                type="button"
                className="lock"
                aria-label={'Lock ' + colour.name}
                title={(locked ? 'Unlock ' : 'Lock ') + colour.name}
                aria-pressed={locked}
                onClick={onLock}
            >
                <Lock aria-hidden="true" size={16} />
            </button>
        </article>
    );
}
