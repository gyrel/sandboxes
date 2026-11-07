(() => {
  const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  document.querySelectorAll("[data-reveal]").forEach((element) => {
    if (reducedMotion || !("IntersectionObserver" in window)) return;

    const words = element.textContent.trim().split(/\s+/);
    element.setAttribute("aria-label", words.join(" "));
    element.setAttribute("aria-hidden", "true");
    element.replaceChildren(
      ...words.flatMap((word, index) => {
        const span = document.createElement("span");
        span.textContent = word;
        span.setAttribute("aria-hidden", "true");
        const items = [span];
        if (index < words.length - 1) items.push(document.createTextNode(" "));
        return items;
      }),
    );
    element.classList.add("is-ready");

    const observer = new IntersectionObserver((entries) => {
      for (const entry of entries) {
        if (!entry.isIntersecting) continue;
        entry.target.classList.add("is-visible");
        observer.unobserve(entry.target);
      }
    }, { threshold: 0.72, rootMargin: "0px 0px -8% 0px" });

    element.querySelectorAll("span").forEach((word) => observer.observe(word));
  });
})();
