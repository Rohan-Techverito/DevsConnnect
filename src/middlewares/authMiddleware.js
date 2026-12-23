import jwt from "jsonwebtoken";

//protected route

export const isSignedIn = async (req, res, next) => {
  try {
    const decode = jwt.verify(req.headers.authorization, process.env.SECRET);
    // req.user = decode;
    next();
  } catch (error) {
    console.log(error);
  }
};
