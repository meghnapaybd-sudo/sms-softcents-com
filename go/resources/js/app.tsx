import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

/*
 * Mobile table cards: copy each column header onto its cells as
 * data-label so app.css can render every data table as stacked
 * label/value cards on phones (no squeezed columns, no sideways
 * scroll). Desktop markup/behaviour is untouched.
 */
function annotateTables() {
    document.querySelectorAll('table').forEach((table) => {
        const heads = [...table.querySelectorAll(':scope > thead > tr > th')];
        if (heads.length < 2) return;
        table.setAttribute('data-mobile-cards', '1');
        const labels = heads.map((th) => (th.textContent ?? '').trim());
        table.querySelectorAll(':scope > tbody > tr').forEach((row) => {
            [...row.children].forEach((cell, i) => {
                if (!(cell instanceof HTMLTableCellElement)) return;
                if (cell.colSpan > 1) {
                    cell.removeAttribute('data-label');
                    cell.setAttribute('data-mobile-empty', '1');
                } else {
                    cell.setAttribute('data-label', labels[i] ?? '');
                }
            });
        });
    });
}

if (typeof window !== 'undefined') {
    const start = () => {
        annotateTables();
        new MutationObserver(() => annotateTables()).observe(document.body, {
            childList: true,
            subtree: true,
        });
    };
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', start);
    } else {
        start();
    }
}

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
});
