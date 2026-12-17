@echo off
rem Despliega el barredor de cola de MUCHI en Windows. La logica vive en deploy-sweeper.sh.
call "%~dp0..\run-bash.cmd" backend/deploy-sweeper.sh %*
exit /b %errorlevel%
