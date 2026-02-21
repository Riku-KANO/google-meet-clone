# Google Meet Clone

## 1. Project Overview

A full-stack clone of a video meeting application built with SvelteKit (Frontend) and Go (Backend API). It utilizes the LiveKit WebRTC framework to establish real-time audio and video communications.

![Home Page Preview](./assets/meeting-room.png)
<br/>
![Meeting Room Preview](./assets/room.png)

## 2. Running Locally

Follow these steps to run the application on your local machine.

### Requirements
- Node.js (with `pnpm` as the package manager for the web client)
- Go (for the API server)
- Docker & Docker Compose (for local PostgreSQL and LiveKit infrastructure)

### Setup Steps

1. **Initialize and start the infrastructure (Database, etc.)**
   ```sh
   make db-up
   make migrate-up
   ```

2. **Start the backend server (API)**
   ```sh
   make run-api
   ```

3. **Start the frontend (Web Client)**
   ```sh
   cd clients/web
   pnpm install
   pnpm run dev
   ```
   After installing the dependencies, the application will typically be accessible at `http://localhost:5173`.

## 3. Running in Dev Environment

*WIP (Work In Progress)*

## 4. Future Works

The following features and improvements are planned for the future:

- Camera background processing (e.g., Virtual Backgrounds using WebAssembly)
- UI and UX improvements
- Infrastructure management (Kubernetes deployment / LiveKit self-hosting compatibility)
- Screen sharing functionality
- System settings (Detailed Audio and Video configuration)
- Authentication and User profiles
