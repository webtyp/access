> Lee `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> Termina por tu cuenta: cuando `gotest` y `langc sync .` pasen y la documentación esté al día, haz commit, push y abre el PR sin preguntar. Si te bloqueas 30 minutos, abre el PR indicando qué falla.

# Plan: Tarjeta 401 de segundo factor e invitación/borrado de passkey en `access/ui` (D7, D9)

## Herramientas
```bash
go install webtyp.com/devflow/cmd/gotest@latest
go install webtyp.com/lang/cmd/langc@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Búsqueda en el ecosistema
- `grep -rn "errMsg" ~/Dev/Project/webtyp/access/ui`: `access/ui/assignmentsview.go:106` muestra `v.errMsg.Set(err.Error())` (`"rpc: 401 Unauthorized"`) al fallar `reload()`. `access/ui/browser.go:11` recibe solo `caller router.Caller`.
- Decisión: **extender** `access/ui` para recibir `view.SecondFactor` (vía `view.BrowserDeps` o campo en `AssignmentsView`) y usar la operación de invitación/borrado de `auth/passkey` (reglas 6 y 7 de D9).

## Puerta de diseño API (`api-design`)
1. **Arte previo:**
   - GitHub Sudo Mode: <https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/sudo-mode>
   - Microsoft Entra Temporary Access Pass: <https://learn.microsoft.com/entra/identity/authentication/howto-authentication-temporary-access-pass>
   - RFC 9470 §3: <https://datatracker.ietf.org/doc/html/rfc9470#section-3>
2. **Prueba del nombre para novatos:** `ScreensWithSecondFactor(d view.BrowserDeps)` o `NewAssignmentsView(caller, secondFactor)` (o aceptar `view.BrowserDeps` manteniendo compatibilidad / actualizando `appkit/browser`).
3. **Libro de complejidad:**
   - Conceptos nuevos: +0 / −0
   - Archivos a tocar: +3 (`ui/browser.go`, `ui/assignmentsview.go`, `tests/`) / −0
   - Líneas en consumidor (`appkit/browser/browser.go:247`): +1 / −0
   - Formas de hacer lo mismo: +0 / −0
4. **Dónde pertenece:** en `webtyp/access/ui`, dueño de la pantalla `#access.assignments`.
5. **Qué borra este cambio:** elimina el error crudo `"rpc: 401 Unauthorized"` en `#access.assignments`.

## APIs usadas
- `view.SecondFactor` (`Verify`, `Enroll`)
- `rpc.Error.Challenge`, `router.ChallengeMFARequired`
- Operación de invitación de `auth/passkey` (`passkey_invitation` create) y borrado de passkey de un usuario

## Etapas

### Etapa 1 — Prueba TDD en rojo
Archivo: `tests/assignments_second_factor_test.go`, `docs/TESTS.md`.
Verificar que cuando `caller` devuelve `&rpc.Error{Status: 401, Challenge: router.ChallengeMFARequired}`, `AssignmentsView` muestra «This section requires a second factor» en lugar de `"rpc: 401 Unauthorized"`, y oculta la lista vacía hasta completar `SecondFactor.Verify`.

### Etapa 2 — Tarjeta MFA y acciones de invitación/borrado
Archivos: `ui/browser.go`, `ui/assignmentsview.go`.
- Cuando `reload()` recibe `ChallengeMFARequired`, mostrar la tarjeta de segundo factor con «Verify with passkey» y «Register passkey» (con campo para código de invitación de 10 dígitos) llamando `v.secondFactor` y re-ejecutando `v.reload()` al tener éxito.
- En cada persona de `AssignmentsView`, agregar botón «Invite passkey» (llama a la operación de invitación de `passkey` y muestra el código de 10 dígitos una sola vez al administrador) y botón «Revoke passkeys» (borra las passkeys de la persona, cerrando su 2FA).

### Etapa 3 — Traducciones (`langc`) y documentación
- Correr `langc sync .` y completar `lang.json`.
- Actualizar `README.md`, `docs/ARCHITECTURE.md` y `docs/TESTS.md`.

## Verificación de entrega
- `gotest` y `langc sync .` en verde.
