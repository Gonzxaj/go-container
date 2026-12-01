<script setup>
import ViewHeader from '../components/ViewHeader.vue'

const features = [
  ['Containers', 'List, start, stop, restart and delete, with live CPU, memory and network stats, streamed logs, and an in-browser shell.'],
  ['Stacks', 'Deploy and manage docker-compose stacks: start, stop, pull latest images and redeploy.'],
  ['Images', 'List local images and clean them up to free disk space.'],
  ['Networks & volumes', 'Create, list and remove.'],
  ['Users & roles', 'Viewer, editor and administrator, with JWT-based authentication.'],
]

const techStack = [
  ['Backend', 'Go, Gin, GORM, PostgreSQL, JWT auth, gorilla/websocket'],
  ['Frontend', 'Vue 3, Vite, Pinia, Vue Router, Headless UI, xterm.js'],
  ['Infra', "Docker & Docker Compose — proxies the host's Docker Engine API via /var/run/docker.sock"],
]

const services = [
  ['front', 'http://localhost:5173', 'Vue dev server (hot reload)'],
  ['app', 'http://localhost:9000', 'Go API server'],
  ['db', 'localhost:5433', 'PostgreSQL'],
]

const roles = [
  ['viewer', 'Default role for self-registered accounts. Can manage their own profile.'],
  ['editor', 'Same as viewer; intended for future write-scoped permissions.'],
  ['administrator', 'Full access: user management and all Docker resources (containers, images, networks, volumes).'],
]

const envVars = [
  ['SECRET_KEY', 'default_secret_key', 'JWT signing secret — change this in production'],
  ['DB_HOST', 'localhost', 'PostgreSQL host'],
  ['DB_PORT', '5432', 'PostgreSQL port'],
  ['DB_USER', 'postgres', 'PostgreSQL user'],
  ['DB_PASSWORD', 'postgres', 'PostgreSQL password'],
  ['DB_NAME', 'go_container', 'PostgreSQL database name'],
  ['DOCKER_SOCKET_PATH', '/var/run/docker.sock', 'Path to the Docker Engine socket'],
  ['CORS_ALLOWED_ORIGIN', 'http://localhost:5173', 'Allowed CORS origin for the API'],
]
</script>

<template>
  <ViewHeader eyebrow="Docs" title="About" />
  <div class="page">
    <div class="about-content">
    <div class="about-card section-gap">
      <img src="/icon.svg" alt="go-container logo" class="about-logo" />
      <h2>go-container</h2>
      <p class="about-lead">
        A lightweight, self-hosted dashboard for managing Docker containers, stacks, images,
        networks and volumes, with role-based access and light or dark mode.
      </p>

      <ul class="about-features">
        <li v-for="[title, desc] in features" :key="title">
          <p class="about-feature-title">{{ title }}</p>
          <p class="about-feature-desc">{{ desc }}</p>
        </li>
      </ul>
    </div>

    <section class="card section-gap">
      <h2 class="section-gap">Tech stack</h2>
      <div class="table-wrap">
        <table>
          <tbody>
            <tr v-for="[layer, stack] in techStack" :key="layer">
              <td style="font-weight: 600; white-space: nowrap">{{ layer }}</td>
              <td>{{ stack }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <section class="card section-gap">
      <h2 class="section-gap">Getting started</h2>
      <p>Prerequisites: Docker and Docker Compose.</p>
      <pre class="section-gap" style="margin-top: 12px">git clone &lt;this-repo&gt;
cd go-container
docker-compose up --build</pre>

      <p>This starts three services:</p>
      <div class="table-wrap section-gap" style="margin-top: 12px">
        <table>
          <thead>
            <tr>
              <th>Service</th>
              <th>URL</th>
              <th>Description</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="[service, url, desc] in services" :key="service">
              <td><code>{{ service }}</code></td>
              <td>{{ url }}</td>
              <td>{{ desc }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <h3 style="margin-top: 28px; margin-bottom: 8px; font-size: 15px">First login</h3>
      <p>
        On first boot, if no administrator account exists yet, one is created automatically and
        its credentials are printed to the backend logs:
      </p>
      <pre class="section-gap" style="margin-top: 12px">docker-compose logs app | grep -A2 "created one"</pre>
      <p>Use those credentials to log in, then create additional users from the Users page.</p>
    </section>

    <section class="card section-gap">
      <h2 class="section-gap">Roles</h2>
      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Role</th>
              <th>Access</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="[role, access] in roles" :key="role">
              <td><code>{{ role }}</code></td>
              <td>{{ access }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <section class="card section-gap">
      <h2 class="section-gap">Local development (without Docker)</h2>
      <p>Backend — uses <a href="https://github.com/air-verse/air" target="_blank" rel="noopener">Air</a> for hot reload:</p>
      <pre class="section-gap" style="margin-top: 12px">cd app
air</pre>
      <p>Frontend:</p>
      <pre class="section-gap" style="margin-top: 12px">cd front
npm install
npm run dev</pre>
    </section>

    <section class="card">
      <h2 class="section-gap">Environment variables</h2>
      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>Variable</th>
              <th>Default</th>
              <th>Description</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="[name, def, desc] in envVars" :key="name">
              <td><code>{{ name }}</code></td>
              <td><code>{{ def }}</code></td>
              <td>{{ desc }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
    </div>
  </div>
</template>
