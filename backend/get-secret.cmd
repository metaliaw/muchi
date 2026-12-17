@echo off
rem Lee el token de MUCHI en Windows. La logica vive en get-secret.sh.
call "%~dp0..\run-bash.cmd" backend/get-secret.sh %*
exit /b %errorlevel%
