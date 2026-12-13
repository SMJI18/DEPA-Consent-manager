export function grantLabel(status, validity, now = Date.now()) {
  if (status !== "active" || !validity) return status;
  const remaining = new Date(validity).getTime() - now;
  return remaining > 0 && remaining <= 7 * 86400000 ? "expiring soon" : status;
}

export function readableLabel(value = "") {
  const text = value.replace(/[._-]+/g, " ").trim();
  return text ? text[0].toUpperCase() + text.slice(1) : "—";
}

export function fieldLabel(key, label) {
  if (label && label !== key) return label;
  return { "student.programme":"Enrolled programme", "student.grade":"Academic grade", "student.name":"Student name" }[key] || readableLabel(key);
}
