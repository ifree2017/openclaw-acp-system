#!/usr/bin/env python3
"""
OpenClaw Workflow Web API Server - Gateway API Proxy
Simplified version: only handles Gateway API calls
"""

import os
import json
import time
import requests
from datetime import datetime
from pathlib import Path
from flask import Flask, request, jsonify, send_from_directory
from flask_cors import CORS

app = Flask(__name__, static_folder='public', static_url_path='')
CORS(app)

# Configuration
ROOT_DIR = Path(__file__).parent.parent
GATEWAY_URL = os.environ.get('GATEWAY_URL', 'http://localhost:18789')
GATEWAY_WS = os.environ.get('GATEWAY_WS', 'ws://localhost:18789')
GATEWAY_TOKEN = os.environ.get('OPENCLAW_GATEWAY_TOKEN', 'openclaw-dev-token')

# Gitea configuration
GITEA_URL = os.environ.get('GITEA_URL', 'http://localhost:3000')
GITEA_USER = os.environ.get('GITEA_USER', 'tang')
GITEA_PASSWORD = os.environ.get('GITEA_PASSWORD', '123456')


# ============================================================
# Gateway API Proxy Functions
# ============================================================

def gateway_get(endpoint):
    """Make GET request to Gateway"""
    try:
        resp = requests.get(f'{GATEWAY_URL}{endpoint}', timeout=10)
        return resp.json() if resp.ok else {'error': resp.text}
    except Exception as e:
        return {'error': str(e)}

def gateway_post(endpoint, data=None):
    """Make POST request to Gateway"""
    try:
        resp = requests.post(f'{GATEWAY_URL}{endpoint}', json=data, timeout=30)
        return resp.json() if resp.ok else {'error': resp.text}
    except Exception as e:
        return {'error': str(e)}

def gateway_ws_endpoint():
    """Get WebSocket endpoint for Gateway"""
    return GATEWAY_WS


# ============================================================
# API Routes
# ============================================================

@app.route('/')
def index():
    """Serve static files"""
    return send_from_directory('public', 'index.html')


@app.route('/api/gateway/health')
def gateway_health():
    """Check Gateway health"""
    try:
        # Try from container name (within Docker network)
        import socket
        sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        sock.settimeout(2)
        
        # Try openclaw-gateway first (Docker network)
        try:
            result = sock.connect_ex(('openclaw-gateway', 18789))
            sock.close()
            if result == 0:
                return jsonify({
                    'healthy': True,
                    'gateway_url': GATEWAY_URL,
                    'ws_url': GATEWAY_WS,
                    'network': 'docker'
                })
        except:
            pass
        
        # Try localhost (host network)
        sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        sock.settimeout(2)
        result = sock.connect_ex(('localhost', 18789))
        sock.close()
        
        return jsonify({
            'healthy': result == 0,
            'gateway_url': GATEWAY_URL,
            'ws_url': GATEWAY_WS,
            'network': 'host' if result == 0 else 'none'
        })
    except Exception as e:
        return jsonify({'healthy': False, 'error': str(e)})


@app.route('/api/gateway/sessions')
def gateway_sessions():
    """Get all Gateway sessions/agents"""
    return gateway_get('/api/sessions')


@app.route('/api/gateway/session/<session_id>')
def gateway_session(session_id):
    """Get specific session info"""
    return gateway_get(f'/api/sessions/{session_id}')


@app.route('/api/gateway/tasks', methods=['GET'])
def gateway_tasks():
    """Get Gateway task status"""
    return gateway_get('/api/tasks')


@app.route('/api/gateway/tasks', methods=['POST'])
def gateway_create_task():
    """Create a task in Gateway"""
    data = request.json
    return gateway_post('/api/tasks', data)


@app.route('/api/gateway/workflow', methods=['GET'])
def gateway_workflow():
    """Get current workflow status"""
    return gateway_get('/api/workflow')


@app.route('/api/gateway/workflow', methods=['POST'])
def gateway_start_workflow():
    """Start a new workflow by calling workflow-release.sh"""
    data = request.json
    requirement = data.get('requirement', '')
    workflow = data.get('workflow', 'default')
    
    if not requirement:
        return jsonify({'error': 'requirement is required'}), 400
    
    import subprocess
    import threading
    import uuid
    
    # Generate a run ID
    run_id = f"wf-{uuid.uuid4().hex[:8]}"
    
    # Run workflow in background
    def run_workflow():
        try:
            script_path = ROOT_DIR / 'scripts' / 'workflow-release.sh'
            subprocess.run(
                ['bash', str(script_path), requirement],
                cwd=str(ROOT_DIR),
                timeout=3600,
                capture_output=True
            )
        except Exception as e:
            print(f"Workflow error: {e}")
    
    thread = threading.Thread(target=run_workflow)
    thread.start()
    
    return jsonify({
        'run_id': run_id,
        'status': 'started',
        'message': 'Workflow started successfully'
    })


@app.route('/api/gateway/workflow/<run_id>')
def gateway_workflow_status(run_id):
    """Get workflow status"""
    # Check if there are recent workflow outputs
    runs_dir = ROOT_DIR / 'runs'
    if runs_dir.exists():
        # Get most recent run
        runs = sorted(runs_dir.iterdir(), key=lambda x: x.stat().st_mtime, reverse=True)
        if runs:
            latest = runs[0]
            status_file = latest / 'release.json'
            if status_file.exists():
                return jsonify({'run_id': latest.name, 'status': 'completed'})
            # Check intermediate stages
            for stage in ['requirement', 'arch', 'design', 'coding', 'test', 'release']:
                if (latest / f'{stage}.json').exists():
                    return jsonify({'run_id': latest.name, 'status': stage})
            return jsonify({'run_id': latest.name, 'status': 'running'})
    
    return jsonify({'run_id': run_id, 'status': 'not_found'})


@app.route('/api/gateway/agents')
def gateway_agents():
    """Get all agents from Gateway"""
    return gateway_get('/api/agents')


# ============================================================
# Gitea API Routes (for viewing results)
# ============================================================

@app.route('/api/gitea/repos')
def gitea_repos():
    """Get all Gitea repositories"""
    try:
        resp = requests.get(
            f'{GITEA_URL}/api/v1/user/repos',
            auth=(GITEA_USER, GITEA_PASSWORD),
            timeout=10
        )
        return resp.json() if resp.ok else {'error': resp.text}
    except Exception as e:
        return {'error': str(e)}


@app.route('/api/gitea/repos/<owner>/<repo>/releases')
def gitea_releases(owner, repo):
    """Get releases for a repository"""
    try:
        resp = requests.get(
            f'{GITEA_URL}/api/v1/repos/{owner}/{repo}/releases',
            auth=(GITEA_USER, GITEA_PASSWORD),
            timeout=10
        )
        return resp.json() if resp.ok else {'error': resp.text}
    except Exception as e:
        return {'error': str(e)}


@app.route('/api/gitea/repos/<owner>/<repo>/archive/<fmt>')
def gitea_download(owner, repo, fmt):
    """Download repository archive"""
    try:
        # Clone to temp and serve
        import tempfile
        import subprocess
        import shutil
        
        clone_url = f'http://{GITEA_USER}:{GITEA_PASSWORD}@{GITEA_URL.replace("http://", "")}/{owner}/{repo}.git'
        
        with tempfile.TemporaryDirectory() as tmpdir:
            subprocess.run(['git', 'clone', '--depth', '1', clone_url, tmpdir], 
                        capture_output=True, timeout=60)
            
            archive_path = f'/tmp/{repo}.{fmt}'
            if fmt == 'zip':
                shutil.make_archive(f'/tmp/{repo}', 'zip', tmpdir)
            else:
                subprocess.run(['tar', 'czf', archive_path, '-C', tmpdir, '.'],
                           capture_output=True, timeout=60)
            
            return send_file(archive_path, as_attachment=True)
    except Exception as e:
        return jsonify({'error': str(e)}), 500


# ============================================================
# Static Files
# ============================================================

@app.route('/<path:filename>')
def static_files(filename):
    """Serve static files"""
    return send_from_directory('public', filename)


if __name__ == '__main__':
    print(f"Starting OpenClaw Gateway Proxy Server...")
    print(f"Gateway URL: {GATEWAY_URL}")
    print(f"WebSocket URL: {GATEWAY_WS}")
    print(f"Gitea URL: {GITEA_URL}")
    app.run(host='0.0.0.0', port=5000, debug=True)
