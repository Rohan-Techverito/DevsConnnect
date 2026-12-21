import { Router } from "express";
import multer from "multer";
import { requireSignIn } from "../middlewares/authMiddleware.js";
import {
  ALLOWED_IMAGE_TYPES,
  MAX_IMAGE_BYTES,
} from "../utils/postValidation.js";
import {
  createPost,
  deletePost,
  getAllPosts,
  getFilteredPosts,
  getSinglePost,
  likePost,
  removeLikePost,
  updatePost,
} from "../controllers/postController.js";

const storage = multer.diskStorage({
  destination: function (req, file, cb) {
    return cb(null, "src/routes/uploads");
  },
  filename: function (req, file, cb) {
    return cb(null, `${Date.now()}-${file.originalname}`);
  },
});

const fileFilter = (req, file, cb) => {
  if (ALLOWED_IMAGE_TYPES.includes(file.mimetype)) {
    return cb(null, true);
  }

  const error = new Error(
    "Thumbnail image must be a JPEG, PNG, WEBP or GIF image"
  );
  error.code = "LIMIT_FILE_TYPE";
  error.status = 400;
  return cb(error);
};

const upload = multer({
  storage,
  limits: { fileSize: MAX_IMAGE_BYTES },
  fileFilter,
});
const postRoutes = Router();

const uploadThumbnail = (req, res, next) => {
  upload.single("thumbnailImage")(req, res, (error) => {
    if (!error) return next();

    if (error instanceof multer.MulterError) {
      const message =
        error.code === "LIMIT_FILE_SIZE"
          ? `Thumbnail image must be ${MAX_IMAGE_BYTES / (1024 * 1024)} MB or smaller`
          : error.message || "Invalid thumbnail image";
      return res.status(400).json({
        status: 400,
        message,
        errors: { thumbnailImage: message },
      });
    }

    if (error.code === "LIMIT_FILE_TYPE" || error.status === 400) {
      return res.status(400).json({
        status: 400,
        message: error.message,
        errors: { thumbnailImage: error.message },
      });
    }

    return next(error);
  });
};

postRoutes.post("/createPost", uploadThumbnail, createPost);
postRoutes.get("/getPosts", getAllPosts);
postRoutes.get("/getPost/:id", getSinglePost);
postRoutes.delete("/deletePost/:id", deletePost);
postRoutes.patch("/ipdatePost/:id", updatePost);
postRoutes.put("/addLike", likePost);
postRoutes.put("/removeLike", removeLikePost);
postRoutes.get("/getFilteredPosts", getFilteredPosts);

export default postRoutes;
