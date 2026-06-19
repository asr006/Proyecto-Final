from fastapi import APIRouter
from sqlmodel import Session, select, create_engine
from models import Usuario
from app.routes.encrypt import cifrar_password, verificar_password


engine = create_engine("sqlite:///usuarios.db")
router= APIRouter()

@router.post("/registro")
def registro(usuario: Usuario):

    if (
        not usuario.nombre.strip() or
        not usuario.apellido.strip() or
        not usuario.fecha_nacimiento.strip() or
        not usuario.correo.strip() or
        not usuario.nickname.strip() or
        not usuario.password.strip()
    ):
        return {"mensaje": "Todos los campos son obligatorios"}
    
    if "@" not in usuario.correo or "." not in usuario.correo:
      return {"mensaje": "Correo inválido"}

    with Session(engine) as session:

        existente = session.exec(
            select(Usuario).where(
                Usuario.nickname == usuario.nickname
            )
        ).first()

        if existente:
            return {"mensaje": "El nickname ya existe"}

        usuario.password = cifrar_password(
            usuario.password
        )

        session.add(usuario)
        session.commit()

    return {"mensaje": "Usuario registrado"}

@router.post("/login")
def login(datos: dict):

    if (
        not datos["nickname"].strip() or
        not datos["password"].strip()
    ):
        return {"mensaje": "Complete todos los campos"}

    with Session(engine) as session:

        usuario = session.exec(
            select(Usuario).where(
                Usuario.nickname == datos["nickname"]
            )
        ).first()

        if not usuario:
            return {"mensaje": "Usuario no encontrado"}

        if verificar_password(
            datos["password"],
            usuario.password
        ):
            return {"mensaje": "Login correcto"}

        return {"mensaje": "Contraseña incorrecta"}

@router.put("/cambiar-password")
def cambiar_password(datos: dict):

    if (
        not datos["nickname"].strip() or
        not datos["password_actual"].strip() or
        not datos["password_nueva"].strip()
    ):
        return {"mensaje": "Complete todos los campos"}

    with Session(engine) as session:

        usuario = session.exec(
            select(Usuario).where(
                Usuario.nickname == datos["nickname"]
            )
        ).first()

        if not usuario:
            return {"mensaje": "Usuario no encontrado"}

        if not verificar_password(
            datos["password_actual"],
            usuario.password
        ):
            return {"mensaje": "Contraseña actual incorrecta"}

        usuario.password = cifrar_password(
            datos["password_nueva"]
        )

        session.add(usuario)
        session.commit()

    return {"mensaje": "Contraseña actualizada"}