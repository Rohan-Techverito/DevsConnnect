import test from "node:test";
import assert from "node:assert/strict";
import { startTestServer } from "./helpers/testServer.js";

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

const makePosts = (count) =>
  Array.from({ length: count }, (_, index) => ({
    id: index + 1,
    name: `Post ${index + 1}`,
    description: `Description ${index + 1}`,
    likes: [],
    user: { name: `User ${index + 1}` },
  }));

const pagedPostsDelegate = (posts, capture) => ({
  count: async () => posts.length,
  findMany: async (args = {}) => {
    if (capture) capture.push(args);
    const skip = args.skip ?? 0;
    const take = args.take ?? posts.length;
    return posts.slice(skip, skip + take);
  },
});

test("getPost returns 404 JSON when post does not exist", async (t) => {
  const ctx = await setup(t);
  const response = await fetch(ctx.url("/api/v1/posts/getPost/404"));
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.status, 404);
});

test("getPost returns 400 for invalid id", async (t) => {
  const ctx = await setup(t);
  const response = await fetch(ctx.url("/api/v1/posts/getPost/not-a-number"));
  const body = await response.json();

  assert.equal(response.status, 400);
  assert.equal(body.status, 400);
});

test("getPost returns the single post object", async (t) => {
  const post = {
    id: 5,
    name: "Portfolio",
    likes: [],
    contributionRequests: [{ id: 1, status: "Accepted" }],
    user: { name: "Alice", collegeName: "MIT" },
  };
  const ctx = await setup(t, {
    posts: { findUnique: async () => post },
  });
  const response = await fetch(
    ctx.url("/api/v1/posts/getPost/5?currentUserId=2")
  );
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.status, 200);
  assert.equal(Array.isArray(body.data), false);
  assert.equal(body.data.id, 5);
  assert.equal(body.data.user, "Alice");
  assert.equal(body.data.collegeName, "MIT");
  assert.equal(body.data.contributionRequests.length, 1);
});

test("deletePost returns 404 when the post does not exist", async (t) => {
  const ctx = await setup(t, {
    posts: { findUnique: async () => null },
  });
  const response = await fetch(ctx.url("/api/v1/posts/deletePost/9"), {
    method: "DELETE",
  });
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.status, 404);
});

test("deletePost removes an existing post and ignores missing thumbnails", async (t) => {
  const ctx = await setup(t, {
    posts: {
      findUnique: async ({ where }) => ({ id: where.id, thumbnailImgURL: "/missing-test-thumbnail.png" }),
      delete: async ({ where }) => ({
        id: where.id,
        thumbnailImgURL: "/missing-test-thumbnail.png",
      }),
    },
  });
  const response = await fetch(ctx.url("/api/v1/posts/deletePost/3"), {
    method: "DELETE",
  });
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.status, 200);
});

test("deletePost returns 400 for invalid id", async (t) => {
  const ctx = await setup(t);
  const response = await fetch(ctx.url("/api/v1/posts/deletePost/abc"), {
    method: "DELETE",
  });
  const body = await response.json();

  assert.equal(response.status, 400);
  assert.equal(body.status, 400);
});

test("addLike returns 404 for a missing post", async (t) => {
  const ctx = await setup(t, {
    posts: { findUnique: async () => null },
  });
  const response = await sendJson(ctx.url("/api/v1/posts/addLike"), "PUT", {
    userID: 2,
    id: 44,
  });
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.status, 404);
});

test("addLike returns 400 for duplicate likes and invalid input", async (t) => {
  const ctx = await setup(t, {
    posts: {
      findUnique: async () => ({ id: 1, likes: ["2"] }),
      update: async () => ({ id: 1, likes: ["2"] }),
    },
  });
  const duplicate = await sendJson(ctx.url("/api/v1/posts/addLike"), "PUT", {
    userID: 2,
    id: 1,
  });
  const duplicateBody = await duplicate.json();
  assert.equal(duplicate.status, 400);
  assert.equal(duplicateBody.status, 400);

  const invalid = await sendJson(ctx.url("/api/v1/posts/addLike"), "PUT", {
    userID: "abc",
    id: 1,
  });
  const invalidBody = await invalid.json();
  assert.equal(invalid.status, 400);
  assert.equal(invalidBody.status, 400);
});

test("addLike adds a like and returns the updated count", async (t) => {
  let updatedLikes;
  const ctx = await setup(t, {
    posts: {
      findUnique: async () => ({ id: 1, likes: [] }),
      update: async ({ data }) => {
        updatedLikes = data.likes;
        return { id: 1, likes: data.likes };
      },
    },
  });
  const response = await sendJson(ctx.url("/api/v1/posts/addLike"), "PUT", {
    userID: 7,
    id: 1,
  });
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.status, 200);
  assert.equal(body.likesCount, 1);
  assert.deepEqual(updatedLikes, ["7"]);
});

test("removeLike returns immediately with 404 for a missing post", async (t) => {
  let updateCalled = false;
  const ctx = await setup(t, {
    posts: {
      findUnique: async () => null,
      update: async () => {
        updateCalled = true;
        return { likes: [] };
      },
    },
  });
  const response = await sendJson(ctx.url("/api/v1/posts/removeLike"), "PUT", {
    userID: 2,
    id: 44,
  });
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.status, 404);
  assert.equal(updateCalled, false);
});

test("removeLike removes the like for an existing post", async (t) => {
  const ctx = await setup(t, {
    posts: {
      findUnique: async () => ({ id: 1, likes: ["2", "3"] }),
      update: async ({ data }) => ({ id: 1, likes: data.likes }),
    },
  });
  const response = await sendJson(ctx.url("/api/v1/posts/removeLike"), "PUT", {
    userID: 2,
    id: 1,
  });
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.status, 200);
  assert.equal(body.likesCount, 1);
});

test("updatePost returns 404 for a missing post", async (t) => {
  const ctx = await setup(t, {
    posts: { findUnique: async () => null },
  });
  const response = await sendJson(
    ctx.url("/api/v1/posts/ipdatePost/99"),
    "PATCH",
    { Title: "Updated" }
  );
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.status, 404);
});

test("updatePost returns 400 for an empty payload", async (t) => {
  let findCalled = false;
  const ctx = await setup(t, {
    posts: {
      findUnique: async () => {
        findCalled = true;
        return { id: 1 };
      },
    },
  });
  const response = await sendJson(
    ctx.url("/api/v1/posts/ipdatePost/1"),
    "PATCH",
    {}
  );
  const body = await response.json();

  assert.equal(response.status, 400);
  assert.equal(body.status, 400);
  assert.equal(findCalled, false);
});

test("updatePost updates an existing post", async (t) => {
  let updateArgs;
  const ctx = await setup(t, {
    posts: {
      findUnique: async ({ where }) => ({ id: where.id }),
      update: async (args) => {
        updateArgs = args;
        return { id: args.where.id, ...args.data };
      },
    },
  });
  const response = await sendJson(
    ctx.url("/api/v1/posts/ipdatePost/7"),
    "PATCH",
    { Title: "New Title", technologiesUsed: "React, Node" }
  );
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.status, 200);
  assert.equal(body.data.name, "New Title");
  assert.deepEqual(updateArgs.data.technologiesUsed, ["React", "Node"]);
});

test("getPosts returns paginated slices and metadata", async (t) => {
  const posts = makePosts(5);
  const calls = [];
  const ctx = await setup(t, {
    posts: pagedPostsDelegate(posts, calls),
  });

  const response = await fetch(
    ctx.url("/api/v1/posts/getPosts?page=2&limit=2")
  );
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.status, 200);
  assert.deepEqual(
    body.data.map((post) => post.id),
    [3, 4]
  );
  assert.equal(body.data[0].user, "User 3");
  assert.deepEqual(body.pagination, {
    page: 2,
    limit: 2,
    total: 5,
    totalPages: 3,
    hasNextPage: true,
    hasPrevPage: true,
  });
  assert.equal(calls[0].skip, 2);
  assert.equal(calls[0].take, 2);
});

test("getPosts uses default pagination metadata", async (t) => {
  const posts = makePosts(5);
  const ctx = await setup(t, {
    posts: pagedPostsDelegate(posts),
  });

  const response = await fetch(ctx.url("/api/v1/posts/getPosts"));
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.data.length, 5);
  assert.deepEqual(body.pagination, {
    page: 1,
    limit: 10,
    total: 5,
    totalPages: 1,
    hasNextPage: false,
    hasPrevPage: false,
  });
});

test("getPosts paginates userId and currentUserId branches", async (t) => {
  const posts = makePosts(4);
  const calls = [];
  const ctx = await setup(t, {
    posts: pagedPostsDelegate(posts, calls),
  });

  const userResponse = await fetch(
    ctx.url("/api/v1/posts/getPosts?userId=5&page=1&limit=2")
  );
  const userBody = await userResponse.json();
  assert.equal(userResponse.status, 200);
  assert.equal(userBody.data.length, 2);
  assert.deepEqual(userBody.pagination, {
    page: 1,
    limit: 2,
    total: 4,
    totalPages: 2,
    hasNextPage: true,
    hasPrevPage: false,
  });
  assert.deepEqual(calls[0].where, { userId: 5 });

  const currentResponse = await fetch(
    ctx.url("/api/v1/posts/getPosts?currentUserId=7&page=2&limit=2")
  );
  const currentBody = await currentResponse.json();
  assert.equal(currentResponse.status, 200);
  assert.equal(currentBody.data.length, 2);
  assert.equal(
    calls[1].include.contributionRequests.where.requesterId,
    7
  );
});

test("getPosts returns 400 for invalid pagination and user ids", async (t) => {
  const ctx = await setup(t);
  const queries = [
    "page=abc",
    "limit=0",
    "limit=101",
    "page=-1",
    "userId=abc",
    "currentUserId=abc",
  ];
  for (const query of queries) {
    const response = await fetch(
      ctx.url(`/api/v1/posts/getPosts?${query}`)
    );
    const body = await response.json();
    assert.equal(response.status, 400, query);
    assert.equal(body.status, 400, query);
  }
});

test("getFilteredPosts requires keyword or collegeName", async (t) => {
  const ctx = await setup(t);
  const missing = await fetch(ctx.url("/api/v1/posts/getFilteredPosts"));
  const missingBody = await missing.json();
  assert.equal(missing.status, 400);
  assert.equal(missingBody.status, 400);

  const blank = await fetch(
    ctx.url("/api/v1/posts/getFilteredPosts?keyword=%20%20")
  );
  const blankBody = await blank.json();
  assert.equal(blank.status, 400);
  assert.equal(blankBody.status, 400);
});

test("getFilteredPosts paginates keyword searches", async (t) => {
  const posts = makePosts(5);
  const calls = [];
  const ctx = await setup(t, {
    posts: pagedPostsDelegate(posts, calls),
  });

  const response = await fetch(
    ctx.url(
      "/api/v1/posts/getFilteredPosts?keyword=%20react%20&page=2&limit=2"
    )
  );
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(body.status, 200);
  assert.deepEqual(
    body.data.map((post) => post.id),
    [3, 4]
  );
  assert.equal(calls[0].where.OR[0].name.contains, "react");
  assert.equal(calls[0].skip, 2);
  assert.equal(calls[0].take, 2);
  assert.deepEqual(body.pagination, {
    page: 2,
    limit: 2,
    total: 5,
    totalPages: 3,
    hasNextPage: true,
    hasPrevPage: true,
  });
});

test("getFilteredPosts collegeName returns the top three most liked posts", async (t) => {
  let findArgs;
  const collegePosts = [
    {
      id: 1,
      name: "One",
      likes: ["a", "b", "c"],
      user: { name: "A", collegeName: "MIT" },
    },
    { id: 2, name: "Two", likes: [], user: { name: "B", collegeName: "MIT" } },
    {
      id: 3,
      name: "Three",
      likes: ["a", "b"],
      user: { name: "C", collegeName: "MIT" },
    },
    {
      id: 4,
      name: "Four",
      likes: ["a", "b", "c", "d"],
      user: { name: "D", collegeName: "MIT" },
    },
  ];
  const ctx = await setup(t, {
    posts: {
      findMany: async (args) => {
        findArgs = args;
        return collegePosts;
      },
    },
  });

  const response = await fetch(
    ctx.url("/api/v1/posts/getFilteredPosts?collegeName=MIT")
  );
  const body = await response.json();

  assert.equal(response.status, 200);
  assert.equal(findArgs.where.user.collegeName, "MIT");
  assert.deepEqual(
    body.data.map((post) => post.id),
    [4, 1, 3]
  );
  assert.deepEqual(
    body.data.map((post) => post.numLikes),
    [4, 3, 2]
  );
});

test("createPost returns 400 when the thumbnail file is missing", async (t) => {
  const ctx = await setup(t);
  const response = await sendJson(
    ctx.url("/api/v1/posts/createPost"),
    "POST",
    {
      Title: "Project",
      Description: "Description",
      technologiesUsed: "React,Node",
      userId: 1,
    }
  );
  const body = await response.json();

  assert.equal(response.status, 400);
  assert.equal(body.status, 400);
  assert.match(body.message, /Thumbnail/);
});

test("createPost returns 400 when required fields are missing", async (t) => {
  const ctx = await setup(t);
  const form = new FormData();
  form.append("Title", "Only a title");
  form.append(
    "thumbnailImage",
    new Blob(["fake image bytes"], { type: "image/png" }),
    "octiq-test-upload.png"
  );

  const response = await fetch(ctx.url("/api/v1/posts/createPost"), {
    method: "POST",
    body: form,
  });
  const body = await response.json();

  assert.equal(response.status, 400);
  assert.equal(body.status, 400);
  assert.ok(body.details.includes("Description"));
  assert.ok(body.details.includes("technologiesUsed"));
  assert.ok(body.details.includes("userId"));
});
