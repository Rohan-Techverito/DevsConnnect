import { Router } from "express";
import { addUser, loginUser } from "../controllers/userController.js";
import { isSignedIn } from "../middlewares/authMiddleware.js";

const router = Router();

router.post("/register", addUser);
router.get("/login", loginUser);

router.get("/userAuth", isSignedIn, (req, res) => {
  res.status(200).send({ ok: true });
});

export default router;
