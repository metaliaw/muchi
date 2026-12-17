@echo off
rem Despliega el backend de MUCHI en Windows. La logica vive en deploy.sh.
call "%~dp0..\run-bash.cmd" backend/deploy.sh %*
exit /b %errorlevel%
