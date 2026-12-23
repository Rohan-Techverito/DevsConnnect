import express from "express";
import {
  getChatRooms,
  getMessages,
  sendMessage,
} from "../controllers/discussController.js";

const discussRoutes = express.Router();

discussRoutes.get("/getChatRooms", getChatRooms);
discussRoutes.post("/sendMessage", sendMessage);
discussRoutes.get("/getMessages/:id", getMessages);

export default discussRoutes;
