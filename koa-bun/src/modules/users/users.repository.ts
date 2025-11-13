import { AppDataSource } from "@/plugins/database.connection";
import { USER } from "@/entities/User.entity";

export const userRepository = () => AppDataSource.getRepository(USER)