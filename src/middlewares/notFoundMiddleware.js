import { sendNotFound } from "../utils/httpResponses.js";

const notFoundMiddleware = (req, res) => {
  return sendNotFound(res, `Route not found: ${req.method} ${req.originalUrl}`);
};

export default notFoundMiddleware;
