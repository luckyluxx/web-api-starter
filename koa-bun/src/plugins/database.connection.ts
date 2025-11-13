import { DataSource } from "typeorm"
import { config } from "@/config";
import type { DataSourceOptions } from "typeorm/browser";

const dbConfig: DataSourceOptions = {
  type: "postgres",
  url: config.dbUrl,
  synchronize: true,
  logging: false,
  entities: config.dbEntitiesPath,
  ssl: false,
  extra: {}
};

// just define another connection to make a multiple database connection
const AppDataSource = new DataSource(dbConfig)

const db = () => {
  const connect = async () => {
    if (AppDataSource.isInitialized)
      return true

    await AppDataSource.initialize()
  }
  return {
    connect,
  }
}

export { db, AppDataSource }