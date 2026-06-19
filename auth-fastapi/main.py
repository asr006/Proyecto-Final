from fastapi import FastAPI
from sqlmodel import SQLModel
from app.routes.auth import router as auth_router, engine
from fastapi.middleware.cors import CORSMiddleware

app = FastAPI()
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)
@app.on_event("startup")
def iniciar_base_datos():
    SQLModel.metadata.create_all(engine)

app.include_router(auth_router)