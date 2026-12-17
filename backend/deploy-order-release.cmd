@echo off
rem Despliega el liberador de ordenes de MUCHI en Windows. La logica vive en deploy-order-release.sh.
call "%~dp0..\run-bash.cmd" backend/deploy-order-release.sh %*
exit /b %errorlevel%
