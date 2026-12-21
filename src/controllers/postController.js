import { getPrisma } from "../db/db.config.js";
import fs from "fs";
import path, { dirname } from "path";
import { fileURLToPath } from "url";
import { buildPaginationMeta, parsePagination } from "../utils/pagination.js";
import {
  parsePositiveInt,
  sendBadRequest,
  sendNotFound,
  sendServerError,
} from "../utils/httpResponses.js";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const normalizeTechnologies = (value) => {
  if (Array.isArray(value)) {
    return value.map((tech) => String(tech).trim()).filter(Boolean);
  }
  if (typeof value === "string") {
    return value
      .split(",")
      .map((tech) => tech.trim())
      .filter(Boolean);
  }
  return [];
};

const removeUploadedFile = async (file) => {
  if (!file?.path) {
    return;
  }
  try {
    await fs.promises.unlink(file.path);
  } catch (error) {
    if (error.code !== "ENOENT") {
      console.error("Failed to remove uploaded file:", error.message);
    }
  }
};

export const createPost = async (req, res) => {
  const uploadedFile = req.file;
  try {
    const {
      Title,
      Description,
      gitHubLink,
      deployedLink,
      demoVideoLink,
      technologiesUsed,
      userId,
    } = req.body || {};

    if (!uploadedFile || !uploadedFile.filename) {
      return sendBadRequest(res, "Thumbnail image is required");
    }

    const missingFields = [];
    if (!Title || !String(Title).trim()) missingFields.push("Title");
    if (!Description || !String(Description).trim()) {
      missingFields.push("Description");
    }
    if (!technologiesUsed) missingFields.push("technologiesUsed");
    if (!userId) missingFields.push("userId");

    const parsedUserId = parsePositiveInt(userId);
    if (userId && parsedUserId === null) {
      missingFields.push("userId");
    }

    if (missingFields.length > 0) {
      await removeUploadedFile(uploadedFile);
      return sendBadRequest(
        res,
        `Missing or invalid required fields: ${missingFields.join(", ")}`,
        missingFields
      );
    }

    const technologies = normalizeTechnologies(technologiesUsed);
    if (technologies.length === 0) {
      await removeUploadedFile(uploadedFile);
      return sendBadRequest(
        res,
        "Missing or invalid required fields: technologiesUsed",
        ["technologiesUsed"]
      );
    }

    const prisma = getPrisma(req);
    const thumbnailImgURL = `/${uploadedFile.filename}`;
    const uploadResult = await prisma.posts.create({
      data: {
        name: String(Title).trim(),
        description: String(Description).trim(),
        gitHubLink: gitHubLink,
        deployedLink: deployedLink,
        demoVideoLink: demoVideoLink,
        technologiesUsed: technologies,
        thumbnailImgURL: thumbnailImgURL,
        userId: parsedUserId,
      },
    });
    await prisma.chatRoom.create({ data: { postId: uploadResult?.id } });
    return res.status(200).json({
      status: 200,
      message: "Post uploaded successfully",
    });
  } catch (error) {
    await removeUploadedFile(uploadedFile);
    return sendServerError(res, "Error while uploading post", error);
  }
};

export const getAllPosts = async (req, res) => {
  try {
    const pagination = parsePagination(req.query);
    if (pagination.error) {
      return sendBadRequest(res, pagination.error);
    }
    const { page, limit, skip } = pagination;
    const prisma = getPrisma(req);

    if (req?.query?.userId !== undefined && req?.query?.userId !== "") {
      const parsedUserId = parsePositiveInt(req.query.userId);
      if (parsedUserId === null) {
        return sendBadRequest(res, "Invalid userId: userId must be a positive integer");
      }
      const where = { userId: parsedUserId };
      const [total, postsData] = await Promise.all([
        prisma.posts.count({ where }),
        prisma.posts.findMany({
          where,
          orderBy: {
            created_at: "asc",
          },
          include: {
            user: {
              select: {
                name: true,
              },
            },
          },
          skip,
          take: limit,
        }),
      ]);
      const moddifiedPostData = postsData?.map((post) => ({
        ...post,
        user: post.user?.name ?? post.user,
      }));
      return res.status(200).json({
        status: 200,
        message: "success",
        data: moddifiedPostData,
        pagination: buildPaginationMeta(total, page, limit),
      });
    }

    const { currentUserId } = req.query;
    if (currentUserId !== undefined && currentUserId !== "") {
      const parsedCurrentUserId = parsePositiveInt(currentUserId);
      if (parsedCurrentUserId === null) {
        return sendBadRequest(
          res,
          "Invalid currentUserId: currentUserId must be a positive integer"
        );
      }
      const [total, postsData] = await Promise.all([
        prisma.posts.count(),
        prisma.posts.findMany({
          orderBy: { created_at: "asc" },
          include: {
            user: { select: { name: true } },
            contributionRequests: {
              where: { requesterId: parsedCurrentUserId },
              select: { status: true },
            },
          },
          skip,
          take: limit,
        }),
      ]);

      const moddifiedPostData = postsData?.map((post) => ({
        ...post,
        user: post.user?.name ?? post.user,
      }));

      return res.status(200).json({
        status: 200,
        message: "success",
        data: moddifiedPostData,
        pagination: buildPaginationMeta(total, page, limit),
      });
    }

    const [total, postsData] = await Promise.all([
      prisma.posts.count(),
      prisma.posts.findMany({
        orderBy: { created_at: "asc" },
        include: { user: { select: { name: true } } },
        skip,
        take: limit,
      }),
    ]);

    const moddifiedPostData = postsData?.map((post) => ({
      ...post,
      user: post.user?.name ?? post.user,
    }));

    return res.status(200).json({
      status: 200,
      message: "success",
      data: moddifiedPostData,
      pagination: buildPaginationMeta(total, page, limit),
    });
  } catch (error) {
    return sendServerError(res, "Error fetching posts", error);
  }
};

export const getSinglePost = async (req, res) => {
  try {
    const pid = parsePositiveInt(req.params.id);
    if (pid === null) {
      return sendBadRequest(res, "Invalid post id: id must be a positive integer");
    }
    const prisma = getPrisma(req);

    const postData = await prisma.posts.findUnique({
      where: {
        id: pid,
      },
      include: {
        user: {
          select: {
            name: true,
            collegeName: true,
          },
        },
        contributionRequests: {
          where: { postId: pid, status: "Accepted" },
          include: {
            requester: { select: { name: true, collegeName: true } },
          },
        },
      },
    });

    if (!postData) {
      return sendNotFound(res, "Post not found");
    }

    return res.status(200).json({
      status: 200,
      message: "success",
      data: {
        ...postData,
        user: postData.user?.name ?? postData.user,
        collegeName: postData.user?.collegeName ?? postData.collegeName,
      },
    });
  } catch (error) {
    return sendServerError(res, "Error getting post", error);
  }
};

export const deletePost = async (req, res) => {
  try {
    const postId = parsePositiveInt(req.params.id);
    if (postId === null) {
      return sendBadRequest(res, "Invalid post id: id must be a positive integer");
    }
    const prisma = getPrisma(req);

    const existingPost = await prisma.posts.findUnique({
      where: { id: postId },
    });
    if (!existingPost) {
      return sendNotFound(res, "Post not found to delete");
    }

    const resultPostDelete = await prisma.posts.delete({
      where: {
        id: postId,
      },
    });

    const databasePath = resultPostDelete?.thumbnailImgURL;
    if (databasePath) {
      const filePath = path.join(
        __dirname,
        "../routes",
        "uploads",
        databasePath
      );
      try {
        await fs.promises.unlink(filePath);
      } catch (error) {
        if (error.code !== "ENOENT") {
          throw error;
        }
      }
    }

    return res.status(200).json({
      status: 200,
      message: "Post Deleted",
    });
  } catch (error) {
    return sendServerError(res, "Error deleting post", error);
  }
};

//Update post Controller
const UPDATABLE_POST_FIELDS = {
  Title: "name",
  name: "name",
  Description: "description",
  description: "description",
  gitHubLink: "gitHubLink",
  deployedLink: "deployedLink",
  demoVideoLink: "demoVideoLink",
  technologiesUsed: "technologiesUsed",
  thumbnailImgURL: "thumbnailImgURL",
};

export const updatePost = async (req, res) => {
  try {
    const postId = parsePositiveInt(req.params.id);
    if (postId === null) {
      return sendBadRequest(res, "Invalid post id: id must be a positive integer");
    }

    const body = req.body || {};
    const updateData = {};
    for (const [field, column] of Object.entries(UPDATABLE_POST_FIELDS)) {
      if (body[field] !== undefined) {
        updateData[column] = body[field];
      }
    }
    if (Object.keys(updateData).length === 0) {
      return sendBadRequest(res, "Request body must include at least one updatable field");
    }
    if (updateData.technologiesUsed !== undefined) {
      updateData.technologiesUsed = normalizeTechnologies(
        updateData.technologiesUsed
      );
    }

    const prisma = getPrisma(req);
    const existingPost = await prisma.posts.findUnique({
      where: { id: postId },
    });
    if (!existingPost) {
      return sendNotFound(res, "Post not found");
    }

    const updatedPost = await prisma.posts.update({
      where: { id: postId },
      data: updateData,
    });

    return res.status(200).json({
      status: 200,
      message: "Post updated successfully",
      data: updatedPost,
    });
  } catch (error) {
    return sendServerError(res, "Internal server Error", error);
  }
};

export const likePost = async (req, res) => {
  try {
    const userId = parsePositiveInt(req.body?.userID);
    const postId = parsePositiveInt(req.body?.id);
    if (userId === null || postId === null) {
      return sendBadRequest(res, "Invalid userID or post id");
    }
    const userIdString = String(userId);
    const prisma = getPrisma(req);

    const postToLike = await prisma.posts.findUnique({
      where: {
        id: postId,
      },
    });
    if (!postToLike) {
      return sendNotFound(res, "post not found");
    }
    const currentLikes = Array.isArray(postToLike.likes) ? postToLike.likes : [];
    if (currentLikes.includes(userIdString)) {
      return sendBadRequest(res, "post already liked");
    }
    const updatedPost = await prisma.posts.update({
      where: {
        id: postId,
      },
      data: {
        likes: [...currentLikes, userIdString],
      },
    });
    return res.status(200).json({
      status: 200,
      message: "Post liked",
      likesCount: updatedPost.likes.length,
    });
  } catch (error) {
    return sendServerError(res, "error while liking a post", error);
  }
};

export const removeLikePost = async (req, res) => {
  try {
    const userID = parsePositiveInt(req.body?.userID);
    const postID = parsePositiveInt(req.body?.id);
    if (userID === null || postID === null) {
      return sendBadRequest(res, "Invalid userID or post id");
    }
    const userIDString = String(userID);
    const prisma = getPrisma(req);

    const postToRemoveLike = await prisma.posts.findUnique({
      where: {
        id: postID,
      },
    });

    if (!postToRemoveLike) {
      return sendNotFound(res, "Post not Found");
    }

    const updatedLikes = (Array.isArray(postToRemoveLike.likes)
      ? postToRemoveLike.likes
      : []
    ).filter((id) => id !== userIDString);

    const updatedPost = await prisma.posts.update({
      where: {
        id: postID,
      },
      data: {
        likes: updatedLikes,
      },
    });
    return res.status(200).json({
      status: 200,
      message: "like removed",
      likesCount: updatedPost.likes.length,
    });
  } catch (error) {
    return sendServerError(res, "error while liking a post", error);
  }
};

export const getFilteredPosts = async (req, res) => {
  try {
    const rawKeyword = req.query.keyword;
    const rawCollegeName = req.query.collegeName;
    const keyword = typeof rawKeyword === "string" ? rawKeyword.trim() : "";
    const collegeName =
      typeof rawCollegeName === "string" ? rawCollegeName.trim() : "";

    if (!keyword && !collegeName) {
      return sendBadRequest(res, "Either keyword or collegeName is required");
    }

    const pagination = parsePagination(req.query);
    if (pagination.error) {
      return sendBadRequest(res, pagination.error);
    }
    const { page, limit, skip } = pagination;
    const prisma = getPrisma(req);

    if (keyword) {
      const where = {
        OR: [
          {
            name: {
              contains: keyword,
              mode: "insensitive", // This makes the search case-insensitive
            },
          },
          {
            description: {
              contains: keyword,
              mode: "insensitive",
            },
          },
          {
            technologiesUsed: {
              has: keyword.toUpperCase(),
            },
          },
        ],
      };
      const [total, posts] = await Promise.all([
        prisma.posts.count({ where }),
        prisma.posts.findMany({
          where,
          include: {
            contributionRequests: true, // Include contribution requests if needed
            user: true,
          },
          skip,
          take: limit,
        }),
      ]);
      const modifiedPosts = posts.map((post) => ({
        ...post,
        user: post.user?.name ?? post.user,
      }));
      return res.status(200).json({
        status: 200,
        message: "success",
        data: modifiedPosts,
        pagination: buildPaginationMeta(total, page, limit),
      });
    }

    const postsData = await prisma.posts.findMany({
      where: {
        user: {
          collegeName: collegeName,
        },
      },
      select: {
        id: true,
        name: true,
        description: true,
        gitHubLink: true,
        deployedLink: true,
        demoVideoLink: true,
        thumbnailImgURL: true,
        technologiesUsed: true,
        created_at: true,
        user: {
          select: {
            name: true,
            collegeName: true,
          },
        },
        likes: true,
      },
    });

    const modifiedPostsData = postsData
      .map((post) => ({
        ...post,
        user: post.user.name,
        collegeName: post.user.collegeName,
        numLikes: post.likes.length,
      }))
      .sort((a, b) => b.numLikes - a.numLikes)
      .slice(0, 3);

    return res.status(200).json({
      status: 200,
      message: "success",
      data: modifiedPostsData,
      pagination: buildPaginationMeta(modifiedPostsData.length, 1, 3),
    });
  } catch (error) {
    return sendServerError(res, "Internal server error, cannot search", error);
  }
};
