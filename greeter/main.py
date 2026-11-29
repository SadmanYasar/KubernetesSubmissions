import os
from fastapi import FastAPI
from fastapi.responses import PlainTextResponse

app = FastAPI()
GREETING = os.environ.get("GREETING", "Hello from version 1!")


@app.get("/", response_class=PlainTextResponse)
def read_root():
    return GREETING