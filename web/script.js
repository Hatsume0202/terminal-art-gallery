/**
 * Terminal Art Gallery - Web Showcase JavaScript
 * Handles navigation, gallery rendering, and terminal-like interactions.
 */

document.addEventListener('DOMContentLoaded', () => {
    initNavigation();
    initGallery();
    renderLogo();
});

/**
 * Navigation tab switching.
 */
function initNavigation() {
    const buttons = document.querySelectorAll('.nav-btn');
    const sections = document.querySelectorAll('.section');

    buttons.forEach(btn => {
        btn.addEventListener('click', () => {
            // Update active button
            buttons.forEach(b => b.classList.remove('active'));
            btn.classList.add('active');

            // Show corresponding section
            const target = btn.dataset.section;
            sections.forEach(s => s.classList.remove('active'));
            document.getElementById(target).classList.add('active');
        });
    });
}

/**
 * Gallery rendering with category filtering.
 */
function initGallery() {
    const grid = document.getElementById('galleryGrid');
    const filterBtns = document.querySelectorAll('.filter-btn');

    let currentCategory = 'all';

    // Load gallery data
    fetch('gallery.json')
        .then(res => res.json())
        .then(data => {
            renderGallery(data.artworks, currentCategory);

            // Filter buttons
            filterBtns.forEach(btn => {
                btn.addEventListener('click', () => {
                    filterBtns.forEach(b => b.classList.remove('active'));
                    btn.classList.add('active');
                    currentCategory = btn.dataset.cat;
                    renderGallery(data.artworks, currentCategory);
                });
            });
        })
        .catch(err => {
            // Fallback: render built-in samples
            const samples = getSampleArtworks();
            renderGallery(samples, currentCategory);

            filterBtns.forEach(btn => {
                btn.addEventListener('click', () => {
                    filterBtns.forEach(b => b.classList.remove('active'));
                    btn.classList.add('active');
                    currentCategory = btn.dataset.cat;
                    renderGallery(samples, currentCategory);
                });
            });
        });
}

/**
 * Render gallery cards.
 */
function renderGallery(artworks, category) {
    const grid = document.getElementById('galleryGrid');
    grid.innerHTML = '';

    const filtered = category === 'all'
        ? artworks
        : artworks.filter(a => a.category === category);

    if (filtered.length === 0) {
        grid.innerHTML = '<p style="color: #8b949e; grid-column: 1/-1;">No artworks found in this category.</p>';
        return;
    }

    filtered.forEach(art => {
        const card = document.createElement('div');
        card.className = 'gallery-card';

        card.innerHTML = `
            <h4>${escapeHtml(art.title)}</h4>
            <div class="cat-label">${escapeHtml(art.category)}</div>
            <pre>${escapeHtml(art.preview || art.content)}</pre>
        `;

        grid.appendChild(card);
    });
}

/**
 * Render ASCII logo with typewriter effect.
 */
function renderLogo() {
    const logo = document.getElementById('logo');
    const logoText = [
        '  ╔══════════════════════════════════════╗',
        '  ║   🎨  TERMINAL  ART  GALLERY  🎨   ║',
        '  ╚══════════════════════════════════════╝',
    ].join('\n');

    // Simple typewriter animation
    let i = 0;
    logo.textContent = '';

    function type() {
        if (i < logoText.length) {
            logo.textContent += logoText[i];
            i++;
            setTimeout(type, 15);
        }
    }

    type();
}

/**
 * Get sample artworks as fallback data.
 */
function getSampleArtworks() {
    return [
        {
            title: 'Cute Cat',
            category: 'animals',
            preview:
                '  /\\_/\\\n' +
                ' ( o.o )\n' +
                '  > ^ <\n' +
                '  meow!'
        },
        {
            title: 'Wise Owl',
            category: 'animals',
            preview:
                '    ___\n' +
                "  .'   '.\n" +
                ' /  o o  \\\n' +
                '  hoot!'
        },
        {
            title: 'Dragon',
            category: 'animals',
            preview:
                '   /\\  /\\\n' +
                '  /  \\/  \\\n' +
                ' /  o  o  \\\n' +
                '  ROAR!'
        },
        {
            title: 'Tropical Fish',
            category: 'animals',
            preview:
                ' .-""-.\n' +
                "| O  O |\n" +
                " | __ |\n" +
                '  blub!'
        },
        {
            title: 'Old Oak Tree',
            category: 'nature',
            preview:
                '    /\\\n' +
                '   /  \\\n' +
                '  /    \\\n' +
                '    ||'
        },
        {
            title: 'Lotus Flower',
            category: 'nature',
            preview:
                '   .---.\n' +
                '  /     \\\n' +
                ' /  .-.  \\\n' +
                '   lotus'
        },
        {
            title: 'Mountain',
            category: 'nature',
            preview:
                '    /\\\n' +
                '   /  \\\n' +
                '  /    \\\n' +
                '  peaks'
        },
        {
            title: 'Radiant Sun',
            category: 'nature',
            preview:
                ' \\  |  /\n' +
                '--====--\n' +
                '  ****\n' +
                '   sun'
        },
        {
            title: 'Hypnotic Spiral',
            category: 'abstract',
            preview:
                '  @@@@@\n' +
                ' @     @\n' +
                '@  @@@ @\n' +
                ' spiral'
        },
        {
            title: 'Flowing Wave',
            category: 'abstract',
            preview:
                '~  ~  ~\n' +
                ' ~  ~  \n' +
                '  ~  ~ \n' +
                '  wave'
        },
        {
            title: 'Star Pattern',
            category: 'abstract',
            preview:
                '   ,O,\n' +
                ' ,OOOOO,\n' +
                ',OOOOOOO\n' +
                '  star'
        }
    ];
}

/**
 * Escape HTML entities.
 */
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
