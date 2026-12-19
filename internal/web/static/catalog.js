(function () {
  const toolbar = document.querySelector(".catalog__toolbar");
  const results = document.getElementById("catalog-results");
  if (!toolbar || !results || !window.fetch || !window.DOMParser) return;

  const searchForm = toolbar.querySelector(".catalog__search");
  const searchInput = document.getElementById("book-search");
  let activeController = null;
  let debounceTimer = null;

  async function loadCatalog(url, pushHistory, syncInput) {
    if (activeController) activeController.abort();
    activeController = new AbortController();
    results.setAttribute("aria-busy", "true");

    try {
      const res = await fetch(url, { signal: activeController.signal });
      if (!res.ok) {
        window.location.href = url;
        return;
      }
      const html = await res.text();
      const doc = new DOMParser().parseFromString(html, "text/html");
      const nextResults = doc.getElementById("catalog-results");
      const nextFilters = doc.querySelector(".catalog__filters");
      const curFilters = toolbar.querySelector(".catalog__filters");
      if (!nextResults || !nextFilters || !curFilters) {
        window.location.href = url;
        return;
      }

      results.innerHTML = nextResults.innerHTML;
      curFilters.innerHTML = nextFilters.innerHTML;

      // Sync hidden inputs and Clear link without disturbing active typing focus.
      const nextForm = doc.querySelector(".catalog__search");
      if (searchForm && nextForm) {
        for (const hidden of searchForm.querySelectorAll('input[type="hidden"]')) {
          hidden.remove();
        }
        for (const hidden of nextForm.querySelectorAll('input[type="hidden"]')) {
          searchForm.prepend(hidden.cloneNode(true));
        }
        const curClear = searchForm.querySelector(".catalog__clear");
        const nextClear = nextForm.querySelector(".catalog__clear");
        if (curClear && !nextClear) curClear.remove();
        if (!curClear && nextClear) searchForm.appendChild(nextClear.cloneNode(true));
        if (curClear && nextClear) curClear.href = nextClear.href;

        if (syncInput && searchInput) {
          const nextInput = doc.getElementById("book-search");
          searchInput.value = nextInput ? nextInput.value : "";
        }
      }

      if (pushHistory === "push") {
        window.history.pushState(null, "", url);
      } else if (pushHistory === "replace") {
        window.history.replaceState(null, "", url);
      }
    } catch (err) {
      if (err.name !== "AbortError") {
        window.location.href = url;
      }
    } finally {
      results.removeAttribute("aria-busy");
    }
  }

  function buildSearchURL() {
    const params = new URLSearchParams();
    for (const hidden of searchForm.querySelectorAll('input[type="hidden"]')) {
      if (hidden.value) params.set(hidden.name, hidden.value);
    }
    const q = searchInput ? searchInput.value.trim() : "";
    if (q) params.set("q", q);
    const qs = params.toString();
    return qs ? "/books?" + qs : "/books";
  }

  toolbar.addEventListener("click", function (e) {
    const link = e.target.closest("a.catalog__filter, a.catalog__clear");
    if (!link) return;
    if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    e.preventDefault();
    loadCatalog(link.getAttribute("href"), "push", true);
  });

  if (searchForm) {
    searchForm.addEventListener("submit", function (e) {
      e.preventDefault();
      clearTimeout(debounceTimer);
      loadCatalog(buildSearchURL(), "push", false);
    });
  }

  if (searchInput) {
    searchInput.addEventListener("input", function () {
      clearTimeout(debounceTimer);
      debounceTimer = setTimeout(function () {
        loadCatalog(buildSearchURL(), "replace", false);
      }, 180);
    });
  }

  window.addEventListener("popstate", function () {
    loadCatalog(window.location.pathname + window.location.search, "none", true);
  });
})();
