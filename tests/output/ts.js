(() => {
  // tests/fixtures/ts/config/app.ts
  var config = {
    name: "jspackr-ts-test",
    version: "1.0.0",
    environment: "development"
  };

  // tests/fixtures/ts/models/user.ts
  var UserModel = class {
    constructor(user) {
      this.user = user;
    }
    user;
    get id() {
      return this.user.id;
    }
    get name() {
      return this.user.name;
    }
    get averageScore() {
      if (this.user.scores.length === 0) {
        return 0;
      }
      const total = this.user.scores.reduce((sum, score) => sum + score, 0);
      return total / this.user.scores.length;
    }
    isAdult() {
      return this.user.age >= 18;
    }
    isActive() {
      return this.user.active;
    }
    toJSON() {
      return {
        id: this.user.id,
        name: this.user.name,
        age: this.user.age,
        active: this.user.active,
        averageScore: Number(this.averageScore.toFixed(2))
      };
    }
  };

  // tests/fixtures/ts/utils/math.ts
  function clamp(value, min, max) {
    return Math.min(Math.max(value, min), max);
  }
  function average(values) {
    if (values.length === 0) {
      return 0;
    }
    return values.reduce((sum, value) => sum + value, 0) / values.length;
  }
  function percentage(value, total) {
    if (total === 0) {
      return 0;
    }
    return value / total * 100;
  }

  // tests/fixtures/ts/utils/logger.ts
  function timestamp() {
    return (/* @__PURE__ */ new Date()).toISOString();
  }
  function log(level, message) {
    const prefix = `[${timestamp()}] [${level.toUpperCase()}]`;
    console.log(`${prefix} ${message}`);
  }
  function info(message) {
    log("info", message);
  }
  function warn(message) {
    log("warn", message);
  }

  // tests/fixtures/ts/services/user-service.ts
  var UserService = class {
    users = [
      {
        id: 1,
        name: "Kaloka",
        age: 15,
        active: true,
        scores: [90, 85, 95, 88]
      },
      {
        id: 2,
        name: "Nanda",
        age: 21,
        active: true,
        scores: [76, 82, 79, 88]
      },
      {
        id: 3,
        name: "Radia",
        age: 17,
        active: false,
        scores: [65, 70, 72, 68]
      }
    ];
    async findById(id) {
      info(`Searching for user ${id}`);
      await new Promise((resolve) => setTimeout(resolve, 10));
      const user = this.users.find((item) => item.id === id);
      if (!user) {
        return null;
      }
      return new UserModel(user);
    }
    getActiveUsers() {
      return this.users.filter((user) => user.active).map((user) => new UserModel(user));
    }
    calculateScore(user) {
      const score = user.averageScore;
      return clamp(score, 0, 100);
    }
  };

  // tests/fixtures/ts/services/stats-service.ts
  function calculateStats(users) {
    const total = users.length;
    const active = users.filter((user) => user.isActive()).length;
    const adults = users.filter((user) => user.isAdult()).length;
    const scores = users.map((user) => user.averageScore);
    return {
      total,
      active,
      adults,
      averageScore: Number(average(scores).toFixed(2)),
      activePercentage: Number(percentage(active, total).toFixed(2))
    };
  }

  // tests/fixtures/ts/index.ts
  async function main() {
    info(`Starting ${config.name} v${config.version}`);
    info(`Environment: ${config.environment}`);
    const userService = new UserService();
    const users = userService.getActiveUsers();
    console.log("\nActive users:");
    for (const user of users) {
      console.log({
        ...user.toJSON(),
        normalizedScore: userService.calculateScore(user)
      });
    }
    const stats = calculateStats(users);
    console.log("\nStatistics:");
    console.table(stats);
    const targetUser = await userService.findById(1);
    if (targetUser) {
      console.log("\nFound user:");
      console.log(targetUser.toJSON());
    } else {
      warn("User not found");
    }
  }
  main().catch((error) => {
    console.error("Application failed:", error);
  });
})();
