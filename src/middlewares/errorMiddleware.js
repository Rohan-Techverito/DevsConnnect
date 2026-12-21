import { sendBadRequest, sendServerError } from "../utils/httpResponses.js";

export const isJsonParseError = (error) => {
  return (
    error instanceof SyntaxError &&
    (error.status === 400 || error.statusCode === 400) &&
    (error.type === "entity.parse.failed" || "body" in error)
  );
};

const errorMiddleware = (error, req, res, next) => {
  if (res.headersSent) {
    return next(error);
  }

  if (isJsonParseError(error)) {
    return sendBadRequest(res, "Malformed JSON in request body");
  }

  return sendServerError(res, "Internal server error", error);
};

export default errorMiddleware;
