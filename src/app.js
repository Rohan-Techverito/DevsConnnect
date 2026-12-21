import express from "express";
import "dotenv/config";
import cors from "cors";
import serveStatic from "serve-static";
import path from "path";
import { fileURLToPath } from "url";
import appRoute from "./routes/index.js";
import notFoundMiddleware from "./middlewares/notFoundMiddleware.js";
import errorMiddleware from "./middlewares/errorMiddleware.js";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const corsOptions = {
  origin: "*", // Allow requests from all origins
  methods: "GET,HEAD,PUT,PATCH,POST,DELETE", // Allow all HTTP methods
  allowedHeaders: "Content-Type,Authorization", // Allow these headers
  credentials: true, // Allow sending cookies across origins
};

const app = express();

// middleware
app.use(cors(corsOptions));
app.use(express.json());
app.use(express.urlencoded({ extended: false }));
app.use(express.static("uploads"));
app.use(serveStatic(path.join(__dirname, "./routes", "uploads")));
app.use(express.static(path.join(__dirname, "../frontend/dist")));
app.use(appRoute);
app.use(notFoundMiddleware);
app.use(errorMiddleware);

export default app;
