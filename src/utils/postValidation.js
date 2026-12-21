export const ALLOWED_IMAGE_TYPES = [
  "image/jpeg",
  "image/png",
  "image/webp",
  "image/gif",
];

export const MAX_IMAGE_BYTES = 5 * 1024 * 1024;

const TITLE_MIN_LENGTH = 3;
const TITLE_MAX_LENGTH = 100;
const DESCRIPTION_MIN_LENGTH = 10;
const DESCRIPTION_MAX_LENGTH = 1000;
const MAX_TECHNOLOGIES = 20;
const MAX_TECHNOLOGY_LENGTH = 50;

const toTrimmedString = (value) => {
  if (typeof value === "string") return value.trim();
  if (typeof value === "number") return String(value).trim();
  return "";
};

const isValidHttpUrl = (value) => {
  try {
    const parsed = new URL(value);
    return (
      (parsed.protocol === "http:" || parsed.protocol === "https:") &&
      Boolean(parsed.hostname)
    );
  } catch {
    return false;
  }
};

const normalizeTechnologies = (value) => {
  if (Array.isArray(value)) {
    return value
      .map((item) => toTrimmedString(item))
      .filter((item) => item.length > 0);
  }

  if (typeof value === "string") {
    return value
      .split(",")
      .map((item) => item.trim())
      .filter((item) => item.length > 0);
  }

  return [];
};

const validateOptionalUrl = (value, field, label, errors) => {
  if (value === undefined || value === null) return null;

  const trimmed = toTrimmedString(value);
  if (!trimmed) return null;

  if (!isValidHttpUrl(trimmed)) {
    errors[field] = `${label} must be a valid http or https URL`;
    return trimmed;
  }

  return trimmed;
};

export const validateCreatePostPayload = ({ body, file } = {}) => {
  const source = body && typeof body === "object" ? body : {};
  const errors = {};

  const Title = toTrimmedString(source.Title);
  if (!Title) {
    errors.Title = "Title is required";
  } else if (
    Title.length < TITLE_MIN_LENGTH ||
    Title.length > TITLE_MAX_LENGTH
  ) {
    errors.Title = `Title must be between ${TITLE_MIN_LENGTH} and ${TITLE_MAX_LENGTH} characters`;
  }

  const Description = toTrimmedString(source.Description);
  if (!Description) {
    errors.Description = "Description is required";
  } else if (
    Description.length < DESCRIPTION_MIN_LENGTH ||
    Description.length > DESCRIPTION_MAX_LENGTH
  ) {
    errors.Description = `Description must be between ${DESCRIPTION_MIN_LENGTH} and ${DESCRIPTION_MAX_LENGTH} characters`;
  }

  const technologiesUsed = normalizeTechnologies(source.technologiesUsed);
  if (technologiesUsed.length === 0) {
    errors.technologiesUsed = "At least one technology is required";
  } else if (technologiesUsed.length > MAX_TECHNOLOGIES) {
    errors.technologiesUsed = `A maximum of ${MAX_TECHNOLOGIES} technologies is allowed`;
  } else if (
    technologiesUsed.some((tech) => tech.length > MAX_TECHNOLOGY_LENGTH)
  ) {
    errors.technologiesUsed = `Each technology must be at most ${MAX_TECHNOLOGY_LENGTH} characters`;
  }

  let userId = null;
  if (typeof source.userId === "number") {
    userId = source.userId;
  } else if (typeof source.userId === "string") {
    const trimmedUserId = source.userId.trim();
    userId = /^\d+$/.test(trimmedUserId) ? Number(trimmedUserId) : null;
  }

  if (!Number.isInteger(userId) || userId <= 0) {
    errors.userId = "A valid positive integer userId is required";
    userId = null;
  }

  const gitHubLink = validateOptionalUrl(
    source.gitHubLink,
    "gitHubLink",
    "GitHub link",
    errors
  );
  const deployedLink = validateOptionalUrl(
    source.deployedLink,
    "deployedLink",
    "Deployed link",
    errors
  );
  const demoVideoLink = validateOptionalUrl(
    source.demoVideoLink,
    "demoVideoLink",
    "Demo video link",
    errors
  );

  const uploadedFile = file || null;
  if (!uploadedFile) {
    errors.thumbnailImage = "Thumbnail image is required";
  } else if (!uploadedFile.filename && !uploadedFile.originalname) {
    errors.thumbnailImage = "Thumbnail image is invalid";
  } else {
    if (
      uploadedFile.mimetype &&
      !ALLOWED_IMAGE_TYPES.includes(uploadedFile.mimetype)
    ) {
      errors.thumbnailImage =
        "Thumbnail image must be a JPEG, PNG, WEBP or GIF image";
    }
    if (
      typeof uploadedFile.size === "number" &&
      uploadedFile.size > MAX_IMAGE_BYTES
    ) {
      errors.thumbnailImage = `Thumbnail image must be ${MAX_IMAGE_BYTES / (1024 * 1024)} MB or smaller`;
    }
  }

  return {
    valid: Object.keys(errors).length === 0,
    errors,
    data: {
      Title,
      Description,
      gitHubLink,
      deployedLink,
      demoVideoLink,
      technologiesUsed,
      userId,
      file: uploadedFile,
    },
  };
};
