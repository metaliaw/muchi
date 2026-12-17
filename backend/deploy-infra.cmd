@echo off
rem Despliega la infraestructura del backend en Windows. La logica vive en deploy-infra.sh.
call "%~dp0..\run-bash.cmd" backend/deploy-infra.sh %*
exit /b %errorlevel%
