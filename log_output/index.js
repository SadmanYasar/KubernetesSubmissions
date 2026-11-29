// GitOps managed via ArgoCD - Exercise 4.7
const http = require("http");
const fs = require("fs");
const path = require("path");

const port = process.env.PORT || 3000;
const pingPongUrl =
  process.env.PING_PONG_URL || "http://ping-pong-svc:80/pings";
const logFile = path.join("/usr/src/app/shared", "log.txt");
const greeterUrl = process.env.GREETER_URL || "http://greeter-svc:80";

async function getPongs() {
  try {
    const res = await fetch(pingPongUrl);
    if (!res.ok) {
      console.error(`Ping-pong service responded with status: ${res.status}`);
      return 0;
    }
    const text = await res.text();
    const match = text.match(/\d+/);
    return match ? parseInt(match[0], 10) : 0;
  } catch (err) {
    console.error(
      `Error connecting to ping-pong service at ${pingPongUrl}:`,
      err.message,
    );
    return 0;
  }
}

async function getGreeting() {
  try {
    const res = await fetch(greeterUrl);
    return res.ok ? (await res.text()).trim() : "unavailable";
  } catch (err) {
    console.error(`Error connecting to greeter at ${greeterUrl}:`, err.message);
    return "unavailable";
  }
}

const server = http.createServer(async (req, res) => {
  if (req.url === "/healthz") {
    try {
      const pingRes = await fetch(pingPongUrl);
      if (pingRes.ok) {
        res.writeHead(200, { "Content-Type": "text/plain" });
        res.end("OK\n");
      } else {
        res.writeHead(500, { "Content-Type": "text/plain" });
        res.end(`Ping-pong not ready (status ${pingRes.status})\n`);
      }
    } catch (err) {
      res.writeHead(500, { "Content-Type": "text/plain" });
      res.end(`Ping-pong unreachable: ${err.message}\n`);
    }
    return;
  }

  if (req.url === "/") {
    if (!fs.existsSync(logFile)) {
      res.writeHead(200, { "Content-Type": "text/plain" });
      res.end("Log file not ready yet — writer is still starting up.\n");
      return;
    }
    const content = fs.readFileSync(logFile, "utf8");
    const lines = content.trim().split("\n");
    const lastLine = lines[lines.length - 1];

    const pongs = await getPongs();
    const greeting = await getGreeting();

    // Read information.txt mapped via volume
    const configFilePath = path.join("/usr/src/app/config", "information.txt");
    let fileContent = "";
    if (fs.existsSync(configFilePath)) {
      fileContent = fs.readFileSync(configFilePath, "utf8").trim();
    }

    // Read env variable MESSAGE
    const messageEnv = process.env.MESSAGE || "";

    // Ensure the lastLine ends with a period if it doesn't already
    const formattedLastLine = lastLine.endsWith(".")
      ? lastLine
      : `${lastLine}.`;

    res.writeHead(200, { "Content-Type": "text/plain" });
    res.end(
      `file content: ${fileContent}\nenv variable: MESSAGE=${messageEnv}\n${formattedLastLine}\nPing / Pongs: ${pongs}\ngreetings: ${greeting}\n`,
    );
  } else {
    res.writeHead(404);
    res.end();
  }
});

server.listen(port, () => {
  console.log(`Reader server started on port ${port}`);
});
