import test from "node:test";
import assert from "node:assert/strict";
import {
  parsePositiveInt,
  sendBadRequest,
  sendNotFound,
  sendServerError,
} from "../../src/utils/httpResponses.js";

const createResponse = () => {
  const res = {
    statusCode: null,
    body: null,
    status(code) {
      this.statusCode = code;
      return this;
    },
    json(body) {
      this.body = body;
      return this;
    },
  };
  return res;
};

test("sendNotFound sets status 404 in HTTP response and body", () => {
  const res = createResponse();
  sendNotFound(res, "Post not found");
  assert.equal(res.statusCode, 404);
  assert.deepEqual(res.body, { status: 404, message: "Post not found" });
});

test("sendBadRequest sets status 400 in HTTP response and body", () => {
  const res = createResponse();
  sendBadRequest(res, "Invalid input");
  assert.equal(res.statusCode, 400);
  assert.deepEqual(res.body, { status: 400, message: "Invalid input" });

  const withDetails = createResponse();
  sendBadRequest(withDetails, "Invalid input", { field: "id" });
  assert.equal(withDetails.statusCode, 400);
  assert.deepEqual(withDetails.body, {
    status: 400,
    message: "Invalid input",
    details: { field: "id" },
  });
});

test("sendServerError sets status 500 in HTTP response and body", () => {
  const res = createResponse();
  const error = new Error("Database exploded");
  error.stack = "Error: Database exploded\n    at secret.js:1:1";
  sendServerError(res, "Something failed", error);
  assert.equal(res.statusCode, 500);
  assert.deepEqual(res.body, {
    status: 500,
    message: "Something failed",
    error: "Database exploded",
  });
  assert.equal(res.body.stack, undefined);

  const stringError = createResponse();
  sendServerError(stringError, "Something failed", "boom");
  assert.equal(stringError.body.error, "boom");
});

test("parsePositiveInt accepts positive integers only", () => {
  assert.equal(parsePositiveInt(1), 1);
  assert.equal(parsePositiveInt(42), 42);
  assert.equal(parsePositiveInt("7"), 7);
  assert.equal(parsePositiveInt(" 12 "), 12);

  for (const invalid of [
    0,
    -1,
    1.5,
    "0",
    "-3",
    "1.5",
    "abc",
    "",
    "  ",
    null,
    undefined,
    true,
    false,
    [],
    {},
    Number.NaN,
    Infinity,
  ]) {
    assert.equal(parsePositiveInt(invalid), null, `expected null for ${String(invalid)}`);
  }
});
