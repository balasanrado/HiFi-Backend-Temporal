# Temporal Go Project Setup (Windows)
Prerequisites
Go: Version 1.24.0 or higher
PostgreSQL: Version 16 or higher
Docker (optional, for containerized development)
Air (for hot reloading during development)
# Installation
   1.clone the repository

    git clone <repository-url> hifi-backend
    cd hifi-backend
    
    2.Install dependencies

        go mod download

    3.Set up environment variables

        Create a .env file in the root directory with the following variables:
            # Temporal
            TEMPORAL_HOST=localhost:7233
            TEMPORAL_NAMESPACE=default
            TEMPORAL_TASK_QUEUE=ITEM_EXPIRY_QUEUE

            # Database
            DB_HOST=localhost
            DB_PORT=5432
            DB_NAME=HiFiBackEnd
            DB_USER=postgres
            DB_PASSWORD=Indu@5794
            DB_SSLMODE=disable

            # Reminder
            REMIND_BEFORE_DAYS=7

# 4. Install Temporal Go SDK

    Install the Temporal Go SDK:

    go get go.temporal.io/sdk

# 5. Install Temporal CLI (Windows)

    Download the Temporal CLI for Windows (amd64) from:

    https://github.com/temporalio/cli/releases

    Extract the archive and place temporal.exe in a directory, for example:

    C:\Users\balak\temporal\temporal.exe


    Add this directory to your system PATH.

# 6. Start Temporal Development Server

    Open a new terminal and run:

    temporal server start-dev


    If the command is not recognized, use the full path:

    "C:\Users\balak\temporal\temporal.exe" server start-dev

# 7. Run Temporal Worker

    Open another terminal window and run:

    go run ./worker

# 8. Run Temporal Client

    Open one more terminal window and run:

    go run ./client
