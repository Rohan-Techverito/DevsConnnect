export const DEFAULT_PAGE = 1;
export const DEFAULT_LIMIT = 10;
export const MAX_LIMIT = 100;

const parseStrictPositiveInt = (value) => {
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

export const parsePagination = (query = {}, options = {}) => {
  const defaultPage = options.defaultPage ?? DEFAULT_PAGE;
  const defaultLimit = options.defaultLimit ?? DEFAULT_LIMIT;
  const maxLimit = options.maxLimit ?? MAX_LIMIT;

  const rawPage = query?.page;
  const rawLimit = query?.limit;

  let page = defaultPage;
  if (rawPage !== undefined && rawPage !== null && rawPage !== "") {
    const parsedPage = parseStrictPositiveInt(rawPage);
    if (parsedPage === null) {
      return { error: "Invalid page value: page must be a positive integer" };
    }
    page = parsedPage;
  }

  let limit = defaultLimit;
  if (rawLimit !== undefined && rawLimit !== null && rawLimit !== "") {
    const parsedLimit = parseStrictPositiveInt(rawLimit);
    if (parsedLimit === null) {
      return { error: "Invalid limit value: limit must be a positive integer" };
    }
    if (parsedLimit > maxLimit) {
      return {
        error: `Invalid limit value: limit must not exceed ${maxLimit}`,
      };
    }
    limit = parsedLimit;
  }

  return {
    page,
    limit,
    skip: (page - 1) * limit,
  };
};

export const buildPaginationMeta = (total = 0, page = DEFAULT_PAGE, limit = DEFAULT_LIMIT) => {
  const safeTotal = Number.isFinite(total) && total > 0 ? total : 0;
  const safePage = Number.isFinite(page) && page > 0 ? page : DEFAULT_PAGE;
  const safeLimit = Number.isFinite(limit) && limit > 0 ? limit : DEFAULT_LIMIT;
  const totalPages = Math.ceil(safeTotal / safeLimit);

  return {
    page: safePage,
    limit: safeLimit,
    total: safeTotal,
    totalPages,
    hasNextPage: safePage < totalPages,
    hasPrevPage: safePage > 1,
  };
};
