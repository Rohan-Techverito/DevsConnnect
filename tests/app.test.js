import test from "node:test";
import assert from "node:assert/strict";
import errorMiddleware from "../src/middlewares/errorMiddleware.js";
import prisma, { getPrisma } from "../src/db/db.config.js";
import { startTestServer } from "./helpers/testServer.js";

const createResponse = () => {
  const res = {
    statusCode: null,
    body: null,
    headersSent: false,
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

test("unknown routes return HTTP 404 JSON", async (t) => {
  const ctx = await startTestServer();
  t.after(() => ctx.close());

  const response = await fetch(ctx.url("/api/v1/this-route-does-not-exist"));
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.status, 404);
  assert.match(body.message, /Route not found/);
});

test("malformed JSON bodies return HTTP 400 JSON", async (t) => {
  const ctx = await startTestServer();
  t.after(() => ctx.close());

  const response = await fetch(ctx.url("/api/v1/posts/addLike"), {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: "{ this is not valid json",
  });
  const body = await response.json();

  assert.equal(response.status, 400);
  assert.equal(body.status, 400);
  assert.match(body.message, /Malformed JSON/);
  assert.equal(body.stack, undefined);
});

test("error middleware converts unexpected errors into HTTP 500 JSON without stack traces", () => {
  const res = createResponse();
  const error = new Error("Unexpected failure");
  error.stack = "Error: Unexpected failure\n    at internal.js:10:5";

  errorMiddleware(error, { method: "GET", originalUrl: "/boom" }, res, () => {});

  assert.equal(res.statusCode, 500);
  assert.equal(res.body.status, 500);
  assert.equal(res.body.error, "Unexpected failure");
  assert.equal(res.body.stack, undefined);
  assert.equal(JSON.stringify(res.body).includes("internal.js"), false);
});

test("error middleware converts JSON parse errors into HTTP 400", () => {
  const res = createResponse();
  const parseError = new SyntaxError("Unexpected token");
  parseError.status = 400;
  parseError.type = "entity.parse.failed";

  errorMiddleware(parseError, { method: "POST", originalUrl: "/x" }, res, () => {});

  assert.equal(res.statusCode, 400);
  assert.equal(res.body.status, 400);
});

test("getPrisma returns injected client when present and singleton otherwise", () => {
  const fake = { marker: true };
  const reqWithInjection = { app: { locals: { prisma: fake } } };
  assert.equal(getPrisma(reqWithInjection), fake);
  assert.equal(getPrisma({ app: { locals: {} } }), prisma);
  assert.equal(getPrisma({}), prisma);
  assert.equal(getPrisma(), prisma);
});
