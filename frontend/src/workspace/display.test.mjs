import { test } from "node:test";
import assert from "node:assert/strict";
import { fieldLabel, grantLabel, readableLabel } from "./display.mjs";

test("only active grants display the expiring-soon presentation", () => {
  const now = Date.parse("2026-12-09T00:00:00Z");
  assert.equal(grantLabel("active","2026-12-10T00:00:00Z",now),"expiring soon");
  assert.equal(grantLabel("revoked","2026-12-10T00:00:00Z",now),"revoked");
  assert.equal(grantLabel("expired","2026-12-01T00:00:00Z",now),"expired");
  assert.equal(grantLabel("active",null,now),"active");
});

test("consent fields prefer their recorded label and present readable fallbacks", () => {
  assert.equal(fieldLabel("student.grade","Transcript grade"),"Transcript grade");
  assert.equal(fieldLabel("student.grade","student.grade"),"Academic grade");
  assert.equal(readableLabel("enrolment-verification"),"Enrolment verification");
});
