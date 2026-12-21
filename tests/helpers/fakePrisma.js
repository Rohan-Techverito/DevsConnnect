const createDefaultPostsDelegate = () => ({
  findMany: async () => [],
  findUnique: async () => null,
  create: async (args = {}) => ({ id: 1, ...args.data }),
  update: async (args = {}) => ({ id: args.where?.id, ...args.data }),
  delete: async (args = {}) => ({ id: args.where?.id, thumbnailImgURL: null }),
  count: async () => 0,
});

const createDefaultUserDelegate = () => ({
  findUnique: async () => null,
  findMany: async () => [],
});

const createDefaultContributionRequestsDelegate = () => ({
  findMany: async () => [],
  findUnique: async () => null,
  create: async (args = {}) => ({ id: 1, ...args.data }),
  update: async (args = {}) => ({ id: args.where?.id, ...args.data }),
  count: async () => 0,
});

const createDefaultChatRoomDelegate = () => ({
  findUnique: async () => null,
  create: async (args = {}) => ({ id: 1, ...args.data }),
});

const createDefaultChatRoomMemberDelegate = () => ({
  create: async (args = {}) => ({ id: 1, ...args.data }),
});

export const createFakePrisma = (overrides = {}) => {
  const defaults = {
    posts: createDefaultPostsDelegate(),
    user: createDefaultUserDelegate(),
    contributionRequests: createDefaultContributionRequestsDelegate(),
    chatRoom: createDefaultChatRoomDelegate(),
    chatRoomMember: createDefaultChatRoomMemberDelegate(),
  };

  const prisma = {
    $connect: async () => {},
    $disconnect: async () => {},
  };

  for (const [model, delegate] of Object.entries(defaults)) {
    prisma[model] = {
      ...delegate,
      ...(overrides[model] || {}),
    };
  }

  return prisma;
};

export default createFakePrisma;
