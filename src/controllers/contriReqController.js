import { getPrisma } from "../db/db.config.js";
import { buildPaginationMeta, parsePagination } from "../utils/pagination.js";
import {
  parsePositiveInt,
  sendBadRequest,
  sendNotFound,
  sendServerError,
} from "../utils/httpResponses.js";

const isNonEmptyString = (value) =>
  typeof value === "string" && value.trim().length > 0;

const parseRatingValue = (value) => {
  if (typeof value === "number") {
    return Number.isInteger(value) && value >= 0 && value <= 5 ? value : null;
  }
  if (typeof value === "string" && /^\d+$/.test(value.trim())) {
    const parsed = Number(value.trim());
    return Number.isInteger(parsed) && parsed >= 0 && parsed <= 5 ? parsed : null;
  }
  return null;
};

export const createContributionRequest = async (req, res) => {
  try {
    const {
      requesterId: rawRequesterId,
      postId: rawPostId,
      status,
      interestDescription,
      wishesToWorkOn,
    } = req.body || {};

    const requesterId = parsePositiveInt(rawRequesterId);
    const postId = parsePositiveInt(rawPostId);
    const invalidFields = [];
    if (requesterId === null) invalidFields.push("requesterId");
    if (postId === null) invalidFields.push("postId");
    if (!isNonEmptyString(status)) invalidFields.push("status");
    if (!isNonEmptyString(interestDescription)) {
      invalidFields.push("interestDescription");
    }
    if (invalidFields.length > 0) {
      return sendBadRequest(
        res,
        `Missing or invalid required fields: ${invalidFields.join(", ")}`,
        invalidFields
      );
    }

    const prisma = getPrisma(req);
    const requester = await prisma.user.findUnique({
      where: { id: requesterId },
    });
    if (!requester) {
      return sendNotFound(res, "Requester not found");
    }
    const post = await prisma.posts.findUnique({
      where: { id: postId },
    });
    if (!post) {
      return sendNotFound(res, "Post not found");
    }

    const result = await prisma.contributionRequests.create({
      data: {
        requesterId: requesterId,
        postId: postId,
        status: status,
        interestDescription: interestDescription,
        wishesToWorkOn:
          typeof wishesToWorkOn === "string" ? wishesToWorkOn : "",
      },
    });

    return res.status(200).json({
      status: 200,
      data: result,
      message: "success",
    });
  } catch (error) {
    return sendServerError(res, "Internal server Error", error);
  }
};

export const updateContributionRequestStatus = async (req, res) => {
  try {
    const { id: rawId, requesterId: rawRequesterId, postId: rawPostId, status } =
      req.body || {};

    const id = parsePositiveInt(rawId);
    const requesterId = parsePositiveInt(rawRequesterId);
    const postId = parsePositiveInt(rawPostId);
    const invalidFields = [];
    if (id === null) invalidFields.push("id");
    if (requesterId === null) invalidFields.push("requesterId");
    if (postId === null) invalidFields.push("postId");
    if (!isNonEmptyString(status)) invalidFields.push("status");
    if (invalidFields.length > 0) {
      return sendBadRequest(
        res,
        `Missing or invalid required fields: ${invalidFields.join(", ")}`,
        invalidFields
      );
    }

    const prisma = getPrisma(req);
    const doesExist = await prisma.contributionRequests.findUnique({
      where: { id: id },
    });
    if (
      !doesExist ||
      doesExist.requesterId !== requesterId ||
      doesExist.postId !== postId
    ) {
      return sendNotFound(res, "Request not found for the post");
    }

    const result = await prisma.contributionRequests.update({
      where: { id: id },
      data: {
        status: status,
      },
    });

    //add the member to the chat room if status is accepted
    let chatRoomUserStatus = 500;
    if (result && status === "Accepted") {
      const chatRoom = await prisma.chatRoom.findUnique({
        where: { postId: postId },
      });
      if (!chatRoom) {
        return sendNotFound(res, "Chat room not found for the post");
      }
      const chatRoomMember = await prisma.chatRoomMember.create({
        data: {
          userId: requesterId,
          chatRoomId: chatRoom.id,
        },
      });
      if (chatRoomMember) {
        chatRoomUserStatus = 200;
      }
    }
    return res.status(200).json({
      status: 200,
      message: "success",
      data: result,
      chatRoomUserStatus: chatRoomUserStatus,
    });
  } catch (error) {
    return sendServerError(res, "Internal server error", error);
  }
};

export const getContributionRequests = async (req, res) => {
  try {
    const userId = parsePositiveInt(req.query.userId);
    if (userId === null) {
      return sendBadRequest(res, "Invalid userId: userId must be a positive integer");
    }
    const pagination = parsePagination(req.query);
    if (pagination.error) {
      return sendBadRequest(res, pagination.error);
    }
    const { page, limit, skip } = pagination;
    const prisma = getPrisma(req);

    const user = await prisma.user.findUnique({
      where: { id: userId },
    });
    if (!user) {
      return sendNotFound(res, "User not found");
    }

    const where = { post: { userId: userId } };
    const [total, requests] = await Promise.all([
      prisma.contributionRequests.count({ where }),
      prisma.contributionRequests.findMany({
        where,
        orderBy: {
          created_at: "asc",
        },
        include: {
          requester: {
            select: {
              name: true,
              collegeName: true,
              email: true,
            },
          },
          post: {
            select: {
              id: true,
              name: true,
            },
          },
        },
        skip,
        take: limit,
      }),
    ]);

    const contributionRequests = requests.map((request) => ({
      ...request,
      requesterName: request.requester?.name,
      collegeName: request.requester?.collegeName,
      postName: request.post?.name,
    }));

    return res.status(200).json({
      status: 200,
      message: "success",
      data: contributionRequests,
      pagination: buildPaginationMeta(total, page, limit),
    });
  } catch (error) {
    return sendServerError(res, "Internal server Error", error);
  }
};

export const getMyContributionRequests = async (req, res) => {
  try {
    const userId = parsePositiveInt(req.query.userId);
    if (userId === null) {
      return sendBadRequest(res, "Invalid userId: userId must be a positive integer");
    }
    const pagination = parsePagination(req.query);
    if (pagination.error) {
      return sendBadRequest(res, pagination.error);
    }
    const { page, limit, skip } = pagination;
    const prisma = getPrisma(req);

    const where = { requesterId: userId };
    const [total, contributionRequests] = await Promise.all([
      prisma.contributionRequests.count({ where }),
      prisma.contributionRequests.findMany({
        where,
        include: {
          post: {
            include: {
              user: { select: { name: true } },
            },
          },
        },
        orderBy: { created_at: "desc" },
        skip,
        take: limit,
      }),
    ]);

    const modifiedContributionRequests = contributionRequests.map(
      (request) => ({
        id: request.id,
        status: request.status,
        interestDescription: request.interestDescription,
        wishesToWorkOn: request.wishesToWorkOn,
        created_at: request.created_at,
        post: {
          id: request.post?.id,
          name: request.post?.name,
          description: request.post?.description,
          user: request.post?.user?.name,
        },
      })
    );
    return res.status(200).json({
      status: 200,
      message: "success",
      data: modifiedContributionRequests,
      pagination: buildPaginationMeta(total, page, limit),
    });
  } catch (error) {
    return sendServerError(res, "Internal Server Error", error);
  }
};

export const updateContributionRequestRating = async (req, res) => {
  try {
    const { reqId: rawReqId, value } = req.body || {};
    const reqId = parsePositiveInt(rawReqId);
    const rating = parseRatingValue(value);
    const invalidFields = [];
    if (reqId === null) invalidFields.push("reqId");
    if (rating === null) invalidFields.push("value");
    if (invalidFields.length > 0) {
      return sendBadRequest(
        res,
        `Missing or invalid required fields: ${invalidFields.join(", ")}`,
        invalidFields
      );
    }

    const prisma = getPrisma(req);
    const existingRequest = await prisma.contributionRequests.findUnique({
      where: { id: reqId },
    });
    if (!existingRequest) {
      return sendNotFound(res, "Contribution request not found");
    }

    await prisma.contributionRequests.update({
      where: { id: reqId },
      data: {
        rating: rating,
      },
    });
    return res.status(200).json({
      status: 200,
      message: "success",
    });
  } catch (error) {
    return sendServerError(
      res,
      "Internal server error cannot update rating",
      error
    );
  }
};
