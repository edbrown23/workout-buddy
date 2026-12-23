// Only the submitted card is swapped. Keep the other lifts open for supersets.
document.addEventListener("htmx:beforeRequest", event => {
  if (event.detail.requestConfig.verb !== "post") return;
  const card = event.target.closest(".lift, .end, .historical");
  if (card) card.querySelector("output").textContent = "Saving…";
});
document.addEventListener("htmx:afterRequest", event => {
  if (event.detail.requestConfig.verb !== "post") return;
  const card = event.target.closest(".lift, .end, .historical");
  if (!card || event.detail.successful) return;
  const status = event.detail.xhr.status;
  card.querySelector("output").textContent = status === 422
    ? event.detail.xhr.responseText
    : "Save unconfirmed. Reload to check saved sets before retrying.";
});

document.addEventListener("click", event => {
  const button = event.target.closest("[data-step]");
  if (!button) return;
  const base = Number(button.parentElement.dataset.base);
  button.form.elements.next.value = Math.max(0, base + Number(button.dataset.step));
});

function refreshReview() {
  const review = document.querySelector(".end");
  if (!review) return;
  const logged = [], untouched = [];
  for (const lift of document.querySelectorAll('.lift[data-state="active"]')) {
    (Number(lift.dataset.count) ? logged : untouched).push(lift.dataset.name);
  }
  review.querySelector(".pending").textContent = [
    logged.length ? "Finish first — " + logged.join(", ") : "",
    untouched.length ? "Untouched — " + untouched.join(", ") : "",
  ].filter(Boolean).join("\n") || "All exercises reviewed.";
  const skip = review.querySelector("input[type=checkbox]");
  skip.checked = false;
  skip.required = untouched.length > 0;
  skip.parentElement.hidden = !skip.required;
  review.querySelector("button").disabled = logged.length > 0;
}
document.addEventListener("DOMContentLoaded", refreshReview);

// The first set replaces the whole screen. Keep the tapped card where it was.
let tapped;
document.addEventListener("htmx:beforeSwap", event => {
  const card = event.detail.requestConfig.elt.closest(".lift");
  tapped = card && event.detail.target.id === "screen" && {id: card.id, top: card.getBoundingClientRect().top};
});
document.addEventListener("htmx:afterSwap", event => {
  if (!tapped || event.detail.elt.id !== "screen") return;
  const card = document.getElementById(tapped.id);
  if (card) scrollBy({top: card.getBoundingClientRect().top - tapped.top, behavior: "instant"});
  tapped = null;
});

document.addEventListener("htmx:afterSwap", event => {
  if (event.detail.elt.closest(".results")) return;
  refreshReview();
  const card = event.detail.elt;
  if (!card.matches('.lift[data-state="done"], .lift[data-state="skipped"]')) return;
  const active = [...document.querySelectorAll('.lift[data-state="active"]')];
  const next = active.find(el => card.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING)
    || active[0];
  const details = next?.querySelector("details") || document.querySelector(".end");
  details.open = true;
  details.scrollIntoView({block: "nearest"});
});

document.addEventListener("htmx:afterRequest", event => {
  if (!event.detail.successful && event.target.matches(".past")) {
    event.target.querySelector(".results").textContent = "Could not load history. Reload to retry.";
  }
});

// An installed app has no browser reload button.
document.addEventListener("click", event => {
  if (event.target.closest(".reload")) location.reload();
});

// A failed tab change would otherwise do nothing. Load it as a full page to show the error and Retry.
for (const failure of ["htmx:sendError", "htmx:responseError"]) {
  document.addEventListener(failure, event => {
    const {boosted, requestConfig, pathInfo} = event.detail;
    if (boosted && requestConfig.verb === "get") location.assign(pathInfo.requestPath);
  });
}

if ("serviceWorker" in navigator) {
  navigator.serviceWorker.register("/sw.js").catch(() => {});
}
