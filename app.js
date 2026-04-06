let currentLang = localStorage.getItem("tun_lang") || "tr";

function setLang(lang) {
    currentLang = lang;
    localStorage.setItem("tun_lang", lang);
    document.querySelectorAll(".lang-btn, .lang-option").forEach(b => b.classList.toggle("active", b.dataset.lang === lang));
    document.documentElement.dir = lang === "ar" ? "rtl" : "ltr";

    const t = i18n[lang];
    document.querySelectorAll("[data-i18n]").forEach(el => {
        const key = el.getAttribute("data-i18n");
        if (t[key]) el.textContent = t[key];
    });
    document.querySelectorAll("[data-i18n-placeholder]").forEach(el => {
        const key = el.getAttribute("data-i18n-placeholder");
        if (t[key]) el.placeholder = t[key];
    });
    document.querySelectorAll("[data-i18n-option]").forEach(el => {
        const key = el.getAttribute("data-i18n-option");
        if (t[key]) el.textContent = t[key];
    });
}

/* ── DOM ── */
const searchInput = document.getElementById("searchInput");
const categorySelect = document.getElementById("categorySelect");
const repoList = document.getElementById("repoList");
const resultCount = document.getElementById("resultCount");
const totalCount = document.getElementById("totalCount");
const emptyState = document.getElementById("emptyState");

totalCount.textContent = repoData.length;

const categories = [...new Set(repoData.map(item => item.category))];
categories.forEach(category => {
    const count = repoData.filter(i => i.category === category).length;
    const option = document.createElement("option");
    option.value = category;
    option.textContent = `${category} (${count})`;
    categorySelect.appendChild(option);
});

function render() {
    const query = searchInput.value.trim().toLowerCase();
    const selected = categorySelect.value;
    const filtered = repoData.filter(item => {
        const matchCategory = selected === "All" || item.category === selected;
        const matchQuery = !query || [item.name, item.category, item.description].join(" ").toLowerCase().includes(query);
        return matchCategory && matchQuery;
    });

    repoList.innerHTML = "";
    resultCount.textContent = filtered.length;
    emptyState.classList.toggle("hidden", filtered.length > 0);

    filtered.forEach(item => {
        const repoHref = categoryRepoMap[item.category];
        const repoMarkup = repoHref
            ? `<a href="${repoHref}" target="_blank" rel="noreferrer" class="text-sm text-zinc-400 hover:text-white hover:underline">Tun Repo</a>`
            : `<span class="text-sm text-zinc-600">Pending</span>`;
        const row = document.createElement("div");
        row.className = "line grid grid-cols-1 md:grid-cols-[minmax(0,1.2fr)_minmax(0,2fr)_100px_100px] gap-2 md:gap-4 px-4 py-4 items-start";
        row.innerHTML = `
            <div>
                <div class="text-white text-sm font-medium">${item.name}</div>
                <div class="text-zinc-500 text-xs mt-1">${item.category}</div>
            </div>
            <div class="text-zinc-400 text-sm">${item.description}</div>
            <div>${repoMarkup}</div>
            <div>
                <a href="${item.url}" target="_blank" rel="noreferrer" class="text-sm text-white hover:underline" data-i18n-link="col_source">Source</a>
            </div>
        `;
        repoList.appendChild(row);
    });
}

searchInput.addEventListener("input", render);
categorySelect.addEventListener("change", render);

/* ── Lang menu ── */
function toggleLangMenu() {
    document.getElementById("langDropdown").classList.toggle("hidden");
}

function closeLangMenu() {
    document.getElementById("langDropdown").classList.add("hidden");
}

document.addEventListener("click", (event) => {
    const menu = document.querySelector(".lang-menu");
    if (menu && !menu.contains(event.target)) closeLangMenu();
});

/* ── Init ── */
setLang(currentLang);
render();
