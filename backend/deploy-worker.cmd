@echo off
rem Despliega el worker privado de MUCHI en Windows. La logica vive en deploy-worker.sh.
call "%~dp0..\run-bash.cmd" backend/deploy-worker.sh %*
exit /b %errorlevel%
