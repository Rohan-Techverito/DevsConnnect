import test from "node:test";
import assert from "node:assert/strict";
import { startTestServer } from "./helpers/testServer.js";

const BASE_PATH = "/api/v1/posts/ContributionRequests";

const setup = async (t, overrides = {}) => {
  const ctx = await startTestServer(overrides);
  t.after(() => ctx.close());
  return ctx;
};

const sendJson = (url, method, body) =>
  fetch(url, {
    method,
    headers: { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });

test("getRequests returns 404 JSON for a missing user", async (t) => {
  const ctx = await setup(t, {
    user: { findUnique: async () => null },
  });
  const response = await fetch(
    ctx.url(`${BASE_PATH}/getRequests?userId=55`)
  );
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.status, 404);
});

test("getRequests returns paginated flattened requests", async (t) => {
  let capturedArgs;
  const requests = [
    {
      id: 11,
      postId: 5,
      status: "Accepted",
      interestDescription: "Love it",
      wishesToWorkOn: "UI",
      created_at: "2026-01-01T00:00:00.000Z",
      requesterId: 8,
      requester: {
        name: "Bob",
        collegeName: "MIT",
        email: "bob@example.com",
      },
      post: { id: 5, name: "Project" },
    },
  ];
  const ctx = await setup(t, {
    user: { findUnique: async () => ({ id: 5, name: "Owner" }) },
    contributionRequests: {
      count: async () => 3,
      findMany: async (args) => {
        capturedArgs = args;
        return requests;
      },
    },
  });

  const response = await fetch(
    ctx.url(`${BASE_PATH}/getRequests?userId=5&page=2&limit=2`)
  );
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.status, 200);
  assert.equal(body.data.length, 1);
  assert.equal(body.data[0].requesterName, "Bob");
  assert.equal(body.data[0].collegeName, "MIT");
  assert.equal(body.data[0].postName, "Project");
  assert.equal(body.data[0].requester.email, "bob@example.com");
  assert.deepEqual(body.pagination, {
    page: 2,
    limit: 2,
    total: 3,
    totalPages: 2,
    hasNextPage: false,
    hasPrevPage: true,
  });
  assert.deepEqual(capturedArgs.where, { post: { userId: 5 } });
  assert.equal(capturedArgs.skip, 2);
  assert.equal(capturedArgs.take, 2);
});

test("getRequests returns 400 for invalid query values", async (t) => {
  const ctx = await setup(t);
  for (const query of ["userId=abc", "userId=5&page=0", "userId=5&limit=101"]) {
    const response = await fetch(
      ctx.url(`${BASE_PATH}/getRequests?${query}`)
    );
    const body = await response.json();
    assert.equal(response.status, 400, query);
    assert.equal(body.status, 400, query);
  }
});

test("getMyRequests returns paginated requests with body status 200", async (t) => {
  let capturedArgs;
  const requests = [
    {
      id: 1,
      status: "Requested",
      interestDescription: "Interested",
      wishesToWorkOn: "API",
      created_at: "2026-02-01T00:00:00.000Z",
      post: {
        id: 9,
        name: "Backend",
        description: "Build it",
        user: { name: "Owner" },
      },
    },
  ];
  const ctx = await setup(t, {
    contributionRequests: {
      count: async () => 5,
      findMany: async (args) => {
        capturedArgs = args;
        return requests;
      },
    },
  });

  const response = await fetch(
    ctx.url(`${BASE_PATH}/getMyRequests?userId=4&page=1&limit=2`)
  );
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.status, 200);
  assert.equal(body.data.length, 1);
  assert.equal(body.data[0].post.user, "Owner");
  assert.equal(body.data[0].postName, undefined);
  assert.deepEqual(body.pagination, {
    page: 1,
    limit: 2,
    total: 5,
    totalPages: 3,
    hasNextPage: true,
    hasPrevPage: false,
  });
  assert.deepEqual(capturedArgs.where, { requesterId: 4 });
  assert.equal(capturedArgs.skip, 0);
  assert.equal(capturedArgs.take, 2);
});

test("getMyRequests returns 400 for invalid userId", async (t) => {
  const ctx = await setup(t);
  const response = await fetch(
    ctx.url(`${BASE_PATH}/getMyRequests?userId=abc`)
  );
  const body = await response.json();

  assert.equal(response.status, 400);
  assert.equal(body.status, 400);
});

test("updateStatus returns 404 for a missing request", async (t) => {
  let updateCalled = false;
  const ctx = await setup(t, {
    contributionRequests: {
      findUnique: async () => null,
      update: async () => {
        updateCalled = true;
        return {};
      },
    },
  });
  const response = await sendJson(
    ctx.url(`${BASE_PATH}/updateStatus`),
    "PUT",
    { id: 1, requesterId: 2, postId: 3, status: "Accepted" }
  );
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.status, 404);
  assert.equal(updateCalled, false);
});

test("updateStatus returns 404 when an accepted request has no chat room", async (t) => {
  const ctx = await setup(t, {
    contributionRequests: {
      findUnique: async () => ({
        id: 1,
        requesterId: 2,
        postId: 3,
        status: "Requested",
      }),
      update: async () => ({
        id: 1,
        requesterId: 2,
        postId: 3,
        status: "Accepted",
      }),
    },
    chatRoom: { findUnique: async () => null },
  });
  const response = await sendJson(
    ctx.url(`${BASE_PATH}/updateStatus`),
    "PUT",
    { id: 1, requesterId: 2, postId: 3, status: "Accepted" }
  );
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.status, 404);
});

test("updateStatus adds a member to the chat room when accepted", async (t) => {
  const ctx = await setup(t, {
    contributionRequests: {
      findUnique: async () => ({
        id: 1,
        requesterId: 2,
        postId: 3,
        status: "Requested",
      }),
      update: async () => ({
        id: 1,
        requesterId: 2,
        postId: 3,
        status: "Accepted",
      }),
    },
    chatRoom: { findUnique: async () => ({ id: 10, postId: 3 }) },
    chatRoomMember: {
      create: async ({ data }) => ({ id: 20, ...data }),
    },
  });
  const response = await sendJson(
    ctx.url(`${BASE_PATH}/updateStatus`),
    "PUT",
    { id: 1, requesterId: 2, postId: 3, status: "Accepted" }
  );
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.status, 200);
  assert.equal(body.chatRoomUserStatus, 200);
});

test("updateStatus returns 400 for invalid input", async (t) => {
  const ctx = await setup(t);
  const response = await sendJson(
    ctx.url(`${BASE_PATH}/updateStatus`),
    "PUT",
    { id: "abc", requesterId: 2, postId: 3, status: "Accepted" }
  );
  const body = await response.json();

  assert.equal(response.status, 400);
  assert.equal(body.status, 400);
});

test("createRequest returns 400 for missing fields", async (t) => {
  const ctx = await setup(t);
  const response = await sendJson(
    ctx.url(`${BASE_PATH}/createRequest`),
    "POST",
    { requesterId: "abc" }
  );
  const body = await response.json();

  assert.equal(response.status, 400);
  assert.equal(body.status, 400);
  assert.ok(body.details.includes("requesterId"));
  assert.ok(body.details.includes("postId"));
  assert.ok(body.details.includes("interestDescription"));
});

test("createRequest returns 404 for a missing requester", async (t) => {
  const ctx = await setup(t, {
    user: { findUnique: async () => null },
  });
  const response = await sendJson(
    ctx.url(`${BASE_PATH}/createRequest`),
    "POST",
    {
      requesterId: 2,
      postId: 3,
      status: "Requested",
      interestDescription: "Interested",
    }
  );
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.status, 404);
});

test("createRequest returns 404 for a missing post", async (t) => {
  const ctx = await setup(t, {
    user: { findUnique: async () => ({ id: 2 }) },
    posts: { findUnique: async () => null },
  });
  const response = await sendJson(
    ctx.url(`${BASE_PATH}/createRequest`),
    "POST",
    {
      requesterId: 2,
      postId: 3,
      status: "Requested",
      interestDescription: "Interested",
    }
  );
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.status, 404);
});

test("createRequest creates a contribution request", async (t) => {
  const ctx = await setup(t, {
    user: { findUnique: async () => ({ id: 2 }) },
    posts: { findUnique: async () => ({ id: 3 }) },
    contributionRequests: {
      create: async ({ data }) => ({ id: 99, ...data }),
    },
  });
  const response = await sendJson(
    ctx.url(`${BASE_PATH}/createRequest`),
    "POST",
    {
      requesterId: 2,
      postId: 3,
      status: "Requested",
      interestDescription: "Interested",
      wishesToWorkOn: "API",
    }
  );
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.status, 200);
  assert.equal(body.data.id, 99);
  assert.equal(body.data.postId, 3);
});

test("updateRating returns 404 for a missing request", async (t) => {
  const ctx = await setup(t, {
    contributionRequests: { findUnique: async () => null },
  });
  const response = await sendJson(
    ctx.url(`${BASE_PATH}/updateRating`),
    "PUT",
    { reqId: 1, value: 4 }
  );
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.status, 404);
});

test("updateRating returns 400 for invalid input", async (t) => {
  const ctx = await setup(t);
  const cases = [
    { reqId: "abc", value: 4 },
    { reqId: 1, value: 6 },
    { reqId: 1, value: "not-a-rating" },
    { reqId: 1 },
  ];
  for (const payload of cases) {
    const response = await sendJson(
      ctx.url(`${BASE_PATH}/updateRating`),
      "PUT",
      payload
    );
    const body = await response.json();
    assert.equal(response.status, 400, JSON.stringify(payload));
    assert.equal(body.status, 400, JSON.stringify(payload));
  }
});

test("updateRating updates an existing request", async (t) => {
  let updateArgs;
  const ctx = await setup(t, {
    contributionRequests: {
      findUnique: async ({ where }) => ({ id: where.id }),
      update: async (args) => {
        updateArgs = args;
        return { id: args.where.id, rating: args.data.rating };
      },
    },
  });
  const response = await sendJson(
    ctx.url(`${BASE_PATH}/updateRating`),
    "PUT",
    { reqId: 1, value: 5 }
  );
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.status, 200);
  assert.equal(updateArgs.data.rating, 5);
});

test("updateRating returns 500 for unexpected Prisma failures", async (t) => {
  const ctx = await setup(t, {
    contributionRequests: {
      findUnique: async () => ({ id: 1 }),
      update: async () => {
        throw new Error("Database unavailable");
      },
    },
  });
  const response = await sendJson(
    ctx.url(`${BASE_PATH}/updateRating`),
    "PUT",
    { reqId: 1, value: 4 }
  );
  const body = await response.json();

  assert.equal(response.status, 500);
  assert.equal(body.status, 500);
  assert.equal(body.error, "Database unavailable");
  assert.equal(body.stack, undefined);
});
