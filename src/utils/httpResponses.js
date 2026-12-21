export const parsePositiveInt = (value) => {
  if (typeof value === "number") {
    return Number.isInteger(value) && value > 0 ? value : null;
  }
  if (typeof value !== "string") {
    return null;
  }
  const trimmed = value.trim();
  if (!/^\d+$/.test(trimmed)) {
    return null;
  }
  const parsed = Number(trimmed);
  return Number.isSafeInteger(parsed) && parsed > 0 ? parsed : null;
};

export const sendNotFound = (res, message = "Resource not found") => {
  return res.status(404).json({ status: 404, message });
};

export const sendBadRequest = (res, message = "Bad request", details) => {
  const body = { status: 400, message };
  if (details !== undefined) {
    body.details = details;
  }
  return res.status(400).json(body);
};

export const sendServerError = (res, message = "Internal server error", error) => {
  const body = { status: 500, message };
  if (error !== undefined && error !== null) {
    body.error = typeof error === "string" ? error : error.message;
  }
  return res.status(500).json(body);
};
