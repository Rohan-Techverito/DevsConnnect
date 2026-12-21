import app from "../../src/app.js";
import { createFakePrisma } from "./fakePrisma.js";

export const startTestServer = async (options = {}) => {
  const prisma = options.prisma ?? createFakePrisma(options);
  app.locals.prisma = prisma;

  const server = await new Promise((resolve) => {
    const started = app.listen(0, "127.0.0.1", () => resolve(started));
  });
  const address = server.address();
  const baseUrl = `http://127.0.0.1:${address.port}`;

  return {
    app,
    prisma,
    server,
    baseUrl,
    url: (pathname) => `${baseUrl}${pathname}`,
    close: () =>
      new Promise((resolve, reject) => {
        server.close((error) => (error ? reject(error) : resolve()));
        if (typeof server.closeIdleConnections === "function") {
          server.closeIdleConnections();
        }
      }),
  };
};

export default startTestServer;
