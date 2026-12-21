import test from "node:test";
import assert from "node:assert/strict";
import {
  DEFAULT_LIMIT,
  DEFAULT_PAGE,
  MAX_LIMIT,
  buildPaginationMeta,
  parsePagination,
} from "../../src/utils/pagination.js";

test("parsePagination uses defaults when query is empty", () => {
  assert.deepEqual(parsePagination({}), {
    page: DEFAULT_PAGE,
    limit: DEFAULT_LIMIT,
    skip: 0,
  });
  assert.deepEqual(parsePagination(), { page: 1, limit: 10, skip: 0 });
});

test("parsePagination parses custom page and limit", () => {
  assert.deepEqual(parsePagination({ page: "3", limit: "25" }), {
    page: 3,
    limit: 25,
    skip: 50,
  });
  assert.deepEqual(parsePagination({ page: 2, limit: 5 }), {
    page: 2,
    limit: 5,
    skip: 5,
  });
});

test("parsePagination accepts the maximum limit and rejects larger values", () => {
  assert.deepEqual(parsePagination({ limit: String(MAX_LIMIT) }), {
    page: 1,
    limit: 100,
    skip: 0,
  });
  const result = parsePagination({ limit: String(MAX_LIMIT + 1) });
  assert.match(result.error, /limit/i);
  assert.equal(result.page, undefined);
});

test("parsePagination rejects non-numeric, zero and negative inputs", () => {
  for (const value of ["abc", "0", "-1", "1.5", ""]) {
    if (value === "") {
      assert.deepEqual(parsePagination({ page: value }), {
        page: 1,
        limit: 10,
        skip: 0,
      });
      continue;
    }
    assert.ok(parsePagination({ page: value }).error, `page ${value}`);
    assert.ok(parsePagination({ limit: value }).error, `limit ${value}`);
  }
  assert.ok(parsePagination({ page: "abc" }).error);
  assert.ok(parsePagination({ page: "0" }).error);
  assert.ok(parsePagination({ page: "-2" }).error);
  assert.ok(parsePagination({ limit: "abc" }).error);
  assert.ok(parsePagination({ limit: "0" }).error);
  assert.ok(parsePagination({ limit: "-5" }).error);
});

test("parsePagination never returns NaN or negative skip values", () => {
  const result = parsePagination({ page: "0", limit: "10" });
  assert.ok(result.error);
  assert.equal(result.skip, undefined);
  assert.ok(!Number.isNaN(result.page));
});

test("buildPaginationMeta handles empty results", () => {
  assert.deepEqual(buildPaginationMeta(0, 1, 10), {
    page: 1,
    limit: 10,
    total: 0,
    totalPages: 0,
    hasNextPage: false,
    hasPrevPage: false,
  });
});

test("buildPaginationMeta handles exact page boundaries", () => {
  assert.deepEqual(buildPaginationMeta(20, 2, 10), {
    page: 2,
    limit: 10,
    total: 20,
    totalPages: 2,
    hasNextPage: false,
    hasPrevPage: true,
  });
});

test("buildPaginationMeta handles partial last pages", () => {
  assert.deepEqual(buildPaginationMeta(21, 1, 10), {
    page: 1,
    limit: 10,
    total: 21,
    totalPages: 3,
    hasNextPage: true,
    hasPrevPage: false,
  });
  assert.deepEqual(buildPaginationMeta(21, 2, 10), {
    page: 2,
    limit: 10,
    total: 21,
    totalPages: 3,
    hasNextPage: true,
    hasPrevPage: true,
  });
  assert.deepEqual(buildPaginationMeta(21, 3, 10), {
    page: 3,
    limit: 10,
    total: 21,
    totalPages: 3,
    hasNextPage: false,
    hasPrevPage: true,
  });
});
