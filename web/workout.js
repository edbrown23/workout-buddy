// Only the submitted card is swapped. Keep the other lifts open for supersets.
document.addEventListener("htmx:beforeRequest", event => {
  const card = event.target.closest(".lift");
  if (card) card.querySelector("output").textContent = "Saving…";
});
document.addEventListener("htmx:afterRequest", event => {
  const card = event.target.closest(".lift");
  if (!card || event.detail.successful) return;
  const status = event.detail.xhr.status;
  card.querySelector("output").textContent = status === 422
    ? "Check the weight and count."
    : "Save unconfirmed. Reload to check saved sets before retrying.";
});
