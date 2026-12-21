import "dotenv/config";
import chalk from "chalk";
import app from "./src/app.js";
import prisma from "./src/db/db.config.js";

const PORT = process.env.PORT || 5000;

app.listen(PORT, () =>
  console.log(chalk.bgBlue(`server running on port ${PORT}`))
);

(async () => {
  try {
    await prisma.$connect();
    console.log(chalk.bgWhite(chalk.green("Connected to the database")));
  } catch (e) {
    console.error(chalk.red("Failed to connect to the database"), e);
  }
})();
