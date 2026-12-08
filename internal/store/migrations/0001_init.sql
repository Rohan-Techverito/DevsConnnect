-- Initial schema: the final state of the Prisma migration history
-- (prisma/migrations through 20240604045140_added_cascaded_deletions).
-- Quoted identifiers and column types match what Prisma creates, so the Go
-- service can run against both new databases and existing Prisma databases.

CREATE TABLE "User" (
    "id" SERIAL NOT NULL,
    "mobileNo" TEXT NOT NULL,
    "name" TEXT NOT NULL,
    "email" TEXT NOT NULL,
    "password" TEXT NOT NULL,
    "collegeName" TEXT NOT NULL,
    "created_At" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "User_pkey" PRIMARY KEY ("id")
);

CREATE UNIQUE INDEX "User_mobileNo_key" ON "User"("mobileNo");
CREATE UNIQUE INDEX "User_email_key" ON "User"("email");

CREATE TABLE "Posts" (
    "id" SERIAL NOT NULL,
    "name" TEXT NOT NULL,
    "description" TEXT NOT NULL,
    "userId" INTEGER NOT NULL,
    "gitHubLink" TEXT,
    "deployedLink" TEXT,
    "likes" TEXT[],
    "demoVideoLink" TEXT,
    "thumbnailImgURL" TEXT,
    "technologiesUsed" TEXT[],
    "created_at" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "Posts_pkey" PRIMARY KEY ("id")
);

CREATE TABLE "ContributionRequests" (
    "id" SERIAL NOT NULL,
    "requesterId" INTEGER NOT NULL,
    "postId" INTEGER NOT NULL,
    "status" TEXT NOT NULL,
    "interestDescription" TEXT NOT NULL,
    "wishesToWorkOn" TEXT NOT NULL,
    "created_at" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "rating" INTEGER NOT NULL DEFAULT 0,
    "chatRoomId" INTEGER,

    CONSTRAINT "ContributionRequests_pkey" PRIMARY KEY ("id")
);

CREATE UNIQUE INDEX "ContributionRequests_requesterId_postId_key"
    ON "ContributionRequests"("requesterId", "postId");

CREATE TABLE "ChatRoom" (
    "id" SERIAL NOT NULL,
    "postId" INTEGER NOT NULL,
    "created_at" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "ChatRoom_pkey" PRIMARY KEY ("id")
);

CREATE UNIQUE INDEX "ChatRoom_postId_key" ON "ChatRoom"("postId");

CREATE TABLE "ChatRoomMember" (
    "id" SERIAL NOT NULL,
    "userId" INTEGER NOT NULL,
    "chatRoomId" INTEGER NOT NULL,
    "joined_at" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "ChatRoomMember_pkey" PRIMARY KEY ("id")
);

CREATE UNIQUE INDEX "ChatRoomMember_userId_chatRoomId_key"
    ON "ChatRoomMember"("userId", "chatRoomId");

CREATE TABLE "Message" (
    "id" SERIAL NOT NULL,
    "chatRoomId" INTEGER NOT NULL,
    "senderId" INTEGER NOT NULL,
    "content" TEXT NOT NULL,
    "sent_at" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "Message_pkey" PRIMARY KEY ("id")
);

ALTER TABLE "Posts" ADD CONSTRAINT "Posts_userId_fkey"
    FOREIGN KEY ("userId") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE "ContributionRequests" ADD CONSTRAINT "ContributionRequests_requesterId_fkey"
    FOREIGN KEY ("requesterId") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE "ContributionRequests" ADD CONSTRAINT "ContributionRequests_postId_fkey"
    FOREIGN KEY ("postId") REFERENCES "Posts"("id") ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE "ContributionRequests" ADD CONSTRAINT "ContributionRequests_chatRoomId_fkey"
    FOREIGN KEY ("chatRoomId") REFERENCES "ChatRoom"("id") ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE "ChatRoom" ADD CONSTRAINT "ChatRoom_postId_fkey"
    FOREIGN KEY ("postId") REFERENCES "Posts"("id") ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE "ChatRoomMember" ADD CONSTRAINT "ChatRoomMember_userId_fkey"
    FOREIGN KEY ("userId") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE "ChatRoomMember" ADD CONSTRAINT "ChatRoomMember_chatRoomId_fkey"
    FOREIGN KEY ("chatRoomId") REFERENCES "ChatRoom"("id") ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE "Message" ADD CONSTRAINT "Message_chatRoomId_fkey"
    FOREIGN KEY ("chatRoomId") REFERENCES "ChatRoom"("id") ON DELETE CASCADE ON UPDATE CASCADE;

ALTER TABLE "Message" ADD CONSTRAINT "Message_senderId_fkey"
    FOREIGN KEY ("senderId") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
