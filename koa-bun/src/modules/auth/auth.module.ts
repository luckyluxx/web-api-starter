import Router from "@koa/router";
import { AuthController } from "./auth.controller";
import { AuthService } from "./auth.service";

const router = new Router();

const authService = new AuthService(); // Singleton creation

const authController = new AuthController(authService);

// routes
router.post("/login", authController.login);

export { router as authRouter, authController };
