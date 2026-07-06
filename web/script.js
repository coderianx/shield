// ─── Theme ───

const themeToggle = document.getElementById("themeToggle");
const html = document.documentElement;

const saved = localStorage.getItem("theme");
if (saved) html.setAttribute("data-theme", saved);
updateIcon();

themeToggle.addEventListener("click", () => {
  const current = html.getAttribute("data-theme");
  const next = current === "dark" ? "light" : "dark";
  html.setAttribute("data-theme", next);
  localStorage.setItem("theme", next);
  updateIcon();
});

function updateIcon() {
  const isDark = html.getAttribute("data-theme") === "dark";
  themeToggle.innerHTML = isDark
    ? '<i class="fa-solid fa-moon"></i>'
    : '<i class="fa-solid fa-sun"></i>';
}

// ─── Copy ───

function copyInstall() {
  const text = "go get github.com/coderianx/shield@latest";
  copyText(text, document.querySelector(".hero-actions .copy-btn"));
}

function copyCode() {
  const code = document.querySelector(".code-block code");
  copyText(code.textContent, document.querySelector(".code-header .copy-btn"));
}

function copyText(text, btn) {
  navigator.clipboard.writeText(text).then(() => {
    const html = btn.innerHTML;
    btn.innerHTML = '<i class="fa-regular fa-check"></i>';
    setTimeout(() => btn.innerHTML = html, 1800);
  });
}
