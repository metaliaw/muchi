@echo off
rem Rota credenciales de MUCHI en Windows. La logica vive en rotate-secret.sh.
call "%~dp0..\run-bash.cmd" backend/rotate-secret.sh %*
exit /b %errorlevel%
