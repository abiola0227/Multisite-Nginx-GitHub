
const express = require("express");
const app = express();

// Allow systemd to pass --port 6002
const portArgIndex = process.argv.indexOf("--port");
const port = portArgIndex !== -1 ? parseInt(process.argv[portArgIndex + 1]) : 3000;


// Simple timestamped logger
function log(level, message, req = null) {
    const logEntry = {
	timestamp: new Date().toISOString().replace(/\.\d{3}Z$/, "Z"),
        level: level,
	service: "node-backend",
	message: message,
	path: req ? req.path : null,
	method: req ? req.method : null,
	client_ip: req ? req.ip : null
    };

    console.log(JSON.stringify(logEntry));
}

// Site1 route
app.get("/node", (req, res) => {
  log("INFO", "Received request", req);
  res.json({ message: "Hello AB from Node backend on site1!" });
});

// Site2 route
app.get("/api", (req, res) => {
  log("INFO", "Received request", req);	
  res.json({ message: "Hello AB from Node backend on site2!" });
});

// --- HEALTH CHECK ENDPOINT ---
app.get("/health", (req, res) => {
  log("INFO", "Received request", req);	
  res.status(200).send("OK");
});

// -----------------------------

app.listen(port, () => {
  log("INFO", `Node backend running on port ${port}`);
});



