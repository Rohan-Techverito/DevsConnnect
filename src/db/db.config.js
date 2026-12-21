import { PrismaClient } from "@prisma/client";

const prisma = new PrismaClient({});

export const getPrisma = (req) => {
  return req?.app?.locals?.prisma ?? prisma;
};

export default prisma;
