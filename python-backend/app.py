import logging
import json
import sys
import argparse
from flask import Flask, jsonify, request


# Configure unified logging
class JSONFormatter(logging.Formatter):
        def format(self, record):
                    log = {
                        "timestamp": self.formatTime(record, "%Y-%m-%dT%H:%M:%S"),
                        "level": record.levelname,
                        "service": "python-backend",
                        "message": record.getMessage(),
                        "path": request.path if request else None,
                        "method": request.method if request else None,
                        "client_ip": request.remote_addr if request else None
                    }
                    return json.dumps(log)

app = Flask(__name__)

# Ensure Flask does NOT override your logging
app.logger.handlers = []
app.logger.propagate = True


handler = logging.StreamHandler(sys.stdout)
handler.setFormatter(JSONFormatter())

logging.basicConfig(level=logging.INFO, handlers=[handler])



@app.route("/api")
def api():
    logging.info(f"Received request from {request.remote_addr} to /api")
    return jsonify({"message": "Hello AB from Python backend!"})

# --- HEALTH CHECK ENDPOINT ---
@app.route("/health")
def health():
    logging.info(f"Received request from {request.remote_addr} to /health")
    return "OK", 200
# -----------------------------

if __name__ == "__main__":
    logging.info("Starting Python backend service...")

    parser = argparse.ArgumentParser()
    parser.add_argument("--port", type=int, default=5000)
    args = parser.parse_args()
    app.run(host="0.0.0.0", port=args.port)

