@echo off
rem Despliega la API publica de MUCHI en Windows. La logica vive en deploy-api.sh.
call "%~dp0..\run-bash.cmd" backend/deploy-api.sh %*
exit /b %errorlevel%
