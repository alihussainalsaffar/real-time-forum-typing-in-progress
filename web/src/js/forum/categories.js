/**
 * FILE: web/js/forum/categories.js
 * PURPOSE: Category loading utilities.
 */

/**
 * FUNCTION: loadCategories
 * PURPOSE: Fetches available categories and creates checkboxes for them.
 */
// loadCategories fetches categories and renders checkbox pills.
export async function loadCategories() {
    const container = document.getElementById('post-categories');
    if (!container || container.children.length > 0) return;

    try {
        const res = await fetch('/api/categories');
        const cats = await res.json();
        container.innerHTML = "";
        cats.forEach(c => {
            const label = document.createElement('label');
            label.className = 'category-pill';
            label.innerHTML = `
                <input type="checkbox" name="categories" value="${c.id}">
                <span>${c.name}</span>
            `;
            container.appendChild(label);
        });
    } catch (e) {
        console.error("Failed to load categories", e);
    }
}

/**
 * FUNCTION: loadFilterCategories
 * PURPOSE: Populates the dropdown menu at the top of the feed.
 */
// loadFilterCategories fetches categories and populates the filter dropdown.
export async function loadFilterCategories() {
    const select = document.getElementById('category-filter');
    if (!select || select.options.length > 1) return;

    try {
        const res = await fetch('/api/categories');
        const cats = await res.json();
        select.innerHTML = '<option value="">All Categories</option>';
        cats.forEach(c => {
            const opt = document.createElement('option');
            opt.value = c.id;
            opt.textContent = c.name;
            select.appendChild(opt);
        });
    } catch (e) {
        console.error(e);
    }
}
