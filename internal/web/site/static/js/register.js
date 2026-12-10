const field = document.getElementById("register-sic");
const options = document.getElementById("register-sic-options");

for (const event of ["focus", "click", "input"]) {
  field.addEventListener(event, () => { options.hidden = false; });
}

options.addEventListener("click", (event) => {
  const option = event.target.closest("button[data-sic]");
  if (!option) return;

  field.value = option.dataset.sic;
  field.form.requestSubmit();
});

field.parentElement.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && !options.hidden) {
    event.preventDefault();
    field.focus();
    options.hidden = true;
    return;
  }

  if (options.hidden || (event.key !== "ArrowDown" && event.key !== "ArrowUp")) return;

  const choices = Array.from(options.querySelectorAll("button[data-sic]"));
  const index = choices.indexOf(document.activeElement);
  const next = event.key === "ArrowDown" ? choices[index + 1] : choices[index - 1];
  event.preventDefault();
  (next ?? field).focus();
});
