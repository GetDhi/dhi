(function () {
  const months = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];
  const pad = value => String(value).padStart(2, "0");
  function dateText(year, month, day, format) {
    return ({"MMM D, YYYY": `${months[month - 1].slice(0,3)} ${day}, ${year}`, "DD/MM/YYYY": `${pad(day)}/${pad(month)}/${year}`, "MM/DD/YYYY": `${pad(month)}/${pad(day)}/${year}`, "YYYY-MM-DD": `${year}-${pad(month)}-${pad(day)}`, "D MMMM YYYY": `${day} ${months[month - 1]} ${year}`})[format || "MMM D, YYYY"];
  }
  function formatDate(value, settings) {
    const parts = new Intl.DateTimeFormat("en-US", {timeZone: settings.timezone || "UTC", year:"numeric", month:"numeric", day:"numeric"}).formatToParts(new Date(value));
    const get = name => Number(parts.find(part => part.type === name).value);
    return dateText(get("year"), get("month"), get("day"), settings.date_format);
  }
  function formatWall(value, settings, datetime) {
    if (!value) return "";
    const [date, clock] = value.split("T"), [year, month, day] = date.split("-").map(Number);
    let text = dateText(year, month, day, settings.date_format);
    if (datetime && clock) {
      const [hour, minute] = clock.split(":").map(Number);
      text += settings.time_format === "12h" ? ` ${hour % 12 || 12}:${pad(minute)} ${hour >= 12 ? "PM" : "AM"}` : ` ${pad(hour)}:${pad(minute)}`;
    }
    return text;
  }
  function parseWall(value, settings, datetime) {
    let date = value.trim(), clock = "";
    if (!date) return "";
    if (datetime) {
      const match = date.match(/^(.*?)\s+(\d{1,2}:\d{2}(?::\d{2})?(?:\s*[AP]M)?)$/i);
      if (!match) throw Error("Enter a date and time.");
      date = match[1]; clock = match[2];
    }
    let year, month, day, match;
    if ((match = date.match(/^(\d{4})-(\d{2})-(\d{2})$/))) [, year, month, day] = match.map(Number);
    else if ((match = date.match(/^(\d{1,2})\/(\d{1,2})\/(\d{4})$/))) {
      year = +match[3]; month = +(settings.date_format === "MM/DD/YYYY" ? match[1] : match[2]); day = +(settings.date_format === "MM/DD/YYYY" ? match[2] : match[1]);
    } else if ((match = date.match(/^([a-z]{3,}) (\d{1,2}),? (\d{4})$/i))) {
      year = +match[3]; day = +match[2]; month = months.findIndex(name => name.toLowerCase().startsWith(match[1].toLowerCase())) + 1;
    } else if ((match = date.match(/^(\d{1,2}) ([a-z]{3,}) (\d{4})$/i))) {
      year = +match[3]; day = +match[1]; month = months.findIndex(name => name.toLowerCase().startsWith(match[2].toLowerCase())) + 1;
    }
    const check = new Date(Date.UTC(year, month - 1, day));
    if (!year || check.getUTCFullYear() !== year || check.getUTCMonth() !== month - 1 || check.getUTCDate() !== day) throw Error("Enter a valid date.");
    let result = `${year}-${pad(month)}-${pad(day)}`;
    if (datetime) {
      const time = clock.match(/^(\d{1,2}):(\d{2})(?::(\d{2}))?\s*(AM|PM)?$/i);
      if (!time || +time[2] > 59 || +(time[3] || 0) > 59) throw Error("Enter a valid time.");
      let hour = +time[1];
      if (settings.time_format === "12h" && !time[4]) throw Error("Include AM or PM.");
      if (time[4]) { if (hour < 1 || hour > 12) throw Error("Enter a valid hour."); hour = hour % 12 + (time[4].toUpperCase() === "PM" ? 12 : 0); }
      if (hour > 23) throw Error("Enter a valid hour.");
      result += `T${pad(hour)}:${time[2]}${time[3] ? ":" + time[3] : ""}`;
    }
    return result;
  }
  function enhanceDateInputs(root, settings) {
    root.querySelectorAll('input[type="date"], input[type="datetime-local"]').forEach(native => {
      if (native.dataset.regional) return;
      native.dataset.regional = "true";
      const datetime = native.type === "datetime-local", wrapper = document.createElement("span"), text = document.createElement("input"), picker = document.createElement("button");
      wrapper.style.cssText = "position:relative;display:flex;align-items:center;width:100%";
      text.type = "text"; text.required = native.required; text.disabled = native.disabled; text.className = native.className;
      text.placeholder = settings.date_format + (datetime ? settings.time_format === "12h" ? " hh:mm AM/PM" : " HH:mm" : "");
      text.style.cssText = "width:100%;padding-right:3rem";
      if (native.id) {text.id = native.id; native.removeAttribute("id");}
      if (native.getAttribute("aria-label")) text.setAttribute("aria-label", native.getAttribute("aria-label"));
      text.value = formatWall(native.value, settings, datetime);
      native.required = false; native.tabIndex = -1; native.setAttribute("aria-hidden", "true");
      native.style.cssText = "position:absolute;right:0;width:2rem;height:2rem;opacity:0;pointer-events:none";
      picker.type = "button"; picker.textContent = "▦"; picker.setAttribute("aria-label", datetime ? "Choose date and time" : "Choose date"); picker.disabled = native.disabled;
      picker.style.cssText = "position:absolute;right:0.25rem;width:2rem;height:2rem;padding:0;background:transparent;color:inherit;border:0";
      picker.onclick = () => native.showPicker();
      native.before(wrapper); wrapper.append(text, native, picker);
      native.addEventListener("change", () => { text.value = formatWall(native.value, settings, datetime); text.setCustomValidity(""); });
      text.addEventListener("input", () => {try { native.value = parseWall(text.value, settings, datetime); text.setCustomValidity(""); } catch (error) {native.value = ""; text.setCustomValidity(error.message);} });
      native.form?.addEventListener("reset", () => setTimeout(() => {text.value = formatWall(native.value, settings, datetime); text.setCustomValidity("");}, 0));
      if (datetime) {const label = document.createElement("small"); label.textContent = settings.timezone; label.style.cssText = "display:block;opacity:.7;font-size:.8em";wrapper.after(label);}
    });
  }
  window.DhiRegional = {formatDate, enhanceDateInputs};
})();
