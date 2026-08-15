import React, { useEffect, useRef, useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';

const CANVAS_WIDTH = 800;
const CANVAS_HEIGHT = 600;

function Game({ playerName, roomId, isSingleMode }) {
  const canvasRef = useRef(null);
  const wsRef = useRef(null);
  const gameStateRef = useRef(null);
  const inputRef = useRef({
    up: false,
    down: false,
    left: false,
    right: false,
    shoot: false,
    charge: false,
    bomb: false,
  });
  const playerIdRef = useRef('');
  const animationRef = useRef(null);
  const lastTimeRef = useRef(0);
  const fpsRef = useRef(0);
  const frameCountRef = useRef(0);
  const fpsTimeRef = useRef(0);

  const [gameState, setGameState] = useState(null);
  const [connected, setConnected] = useState(false);
  const [showLowFpsWarning, setShowLowFpsWarning] = useState(false);
  const navigate = useNavigate();

  const connectWebSocket = useCallback(() => {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${protocol}//${window.location.host}/ws?name=${encodeURIComponent(playerName)}${roomId ? '&roomId=' + encodeURIComponent(roomId) : ''}${isSingleMode ? '&singleMode=true' : ''}`;

    const ws = new WebSocket(wsUrl);
    wsRef.current = ws;

    ws.onopen = () => {
      setConnected(true);
    };

    ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        if (msg.type === 'join') {
          const payload = msg.payload;
          playerIdRef.current = payload.playerId;
        } else if (msg.type === 'state') {
          const state = msg.payload;
          gameStateRef.current = state;
          setGameState(state);
        }
      } catch (e) {
        console.error('Error parsing message:', e, event.data);
      }
    };

    ws.onclose = () => {
      setConnected(false);
    };

    ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };
  }, [playerName, roomId, isSingleMode]);

  const sendInput = useCallback(() => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN && playerIdRef.current) {
      const msg = {
        type: 'input',
        payload: {
          playerId: playerIdRef.current,
          input: inputRef.current,
        },
      };
      wsRef.current.send(JSON.stringify(msg));
    }
  }, []);

  const sendStart = useCallback(() => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type: 'start' }));
    }
  }, []);

  useEffect(() => {
    connectWebSocket();

    return () => {
      if (wsRef.current) {
        wsRef.current.close();
      }
    };
  }, [connectWebSocket]);

  useEffect(() => {
    const handleKeyDown = (e) => {
      switch (e.key.toLowerCase()) {
        case 'w':
        case 'arrowup':
          inputRef.current.up = true;
          break;
        case 's':
        case 'arrowdown':
          inputRef.current.down = true;
          break;
        case 'a':
        case 'arrowleft':
          inputRef.current.left = true;
          break;
        case 'd':
        case 'arrowright':
          inputRef.current.right = true;
          break;
        case 'j':
        case 'z':
          inputRef.current.shoot = true;
          break;
        case 'k':
        case 'x':
          inputRef.current.charge = true;
          break;
        case 'l':
        case 'c':
          inputRef.current.bomb = true;
          break;
        case ' ':
          e.preventDefault();
          sendStart();
          break;
      }
    };

    const handleKeyUp = (e) => {
      switch (e.key.toLowerCase()) {
        case 'w':
        case 'arrowup':
          inputRef.current.up = false;
          break;
        case 's':
        case 'arrowdown':
          inputRef.current.down = false;
          break;
        case 'a':
        case 'arrowleft':
          inputRef.current.left = false;
          break;
        case 'd':
        case 'arrowright':
          inputRef.current.right = false;
          break;
        case 'j':
        case 'z':
          inputRef.current.shoot = false;
          break;
        case 'k':
        case 'x':
          inputRef.current.charge = false;
          break;
        case 'l':
        case 'c':
          inputRef.current.bomb = false;
          break;
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    window.addEventListener('keyup', handleKeyUp);

    return () => {
      window.removeEventListener('keydown', handleKeyDown);
      window.removeEventListener('keyup', handleKeyUp);
    };
  }, [sendStart]);

  useEffect(() => {
    const inputInterval = setInterval(sendInput, 1000 / 60);
    return () => clearInterval(inputInterval);
  }, [sendInput]);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;

    const ctx = canvas.getContext('2d');

    const gameLoop = (timestamp) => {
      const deltaTime = timestamp - lastTimeRef.current;
      lastTimeRef.current = timestamp;

      frameCountRef.current++;
      fpsTimeRef.current += deltaTime;
      if (fpsTimeRef.current >= 1000) {
        fpsRef.current = Math.round(frameCountRef.current * 1000 / fpsTimeRef.current);
        frameCountRef.current = 0;
        fpsTimeRef.current = 0;

        if (fpsRef.current < 30) {
          setShowLowFpsWarning(true);
        } else {
          setShowLowFpsWarning(false);
        }
      }

      render(ctx);
      animationRef.current = requestAnimationFrame(gameLoop);
    };

    animationRef.current = requestAnimationFrame(gameLoop);

    return () => {
      if (animationRef.current) {
        cancelAnimationFrame(animationRef.current);
      }
    };
  }, []);

  const render = (ctx) => {
    ctx.fillStyle = '#0a0a1a';
    ctx.fillRect(0, 0, CANVAS_WIDTH, CANVAS_HEIGHT);

    drawStars(ctx);

    const state = gameStateRef.current;
    if (!state) return;

    if (state.boss) {
      drawBoss(ctx, state.boss);
      if (state.boss.shields) {
        state.boss.shields.forEach(shield => drawShield(ctx, shield));
      }
    }

    if (state.bullets) {
      state.bullets.forEach(bullet => drawBullet(ctx, bullet));
    }

    if (state.lasers) {
      state.lasers.forEach(laser => drawLaser(ctx, laser));
    }

    if (state.powerUps) {
      state.powerUps.forEach(powerUp => drawPowerUp(ctx, powerUp));
    }

    if (state.players) {
      Object.values(state.players).forEach(player => drawPlayer(ctx, player));
    }

    drawUI(ctx, state);
  };

  const drawStars = (ctx) => {
    ctx.fillStyle = 'rgba(255, 255, 255, 0.5)';
    for (let i = 0; i < 50; i++) {
      const x = (i * 123 + Date.now() * 0.01) % CANVAS_WIDTH;
      const y = (i * 67 + Date.now() * 0.02) % CANVAS_HEIGHT;
      ctx.beginPath();
      ctx.arc(x, y, 1, 0, Math.PI * 2);
      ctx.fill();
    }
  };

  const drawPlayer = (ctx, player) => {
    if (!player.isAlive) return;

    ctx.save();
    ctx.translate(player.position.x, player.position.y);

    if (player.isInvincible && Math.floor(Date.now() / 100) % 2 === 0) {
      ctx.globalAlpha = 0.5;
    }

    ctx.fillStyle = player.color;
    ctx.beginPath();
    ctx.moveTo(20, 0);
    ctx.lineTo(-15, -15);
    ctx.lineTo(-10, 0);
    ctx.lineTo(-15, 15);
    ctx.closePath();
    ctx.fill();

    ctx.fillStyle = '#fff';
    ctx.beginPath();
    ctx.arc(0, 0, player.hitboxRadius, 0, Math.PI * 2);
    ctx.fill();

    if (player.hasShield) {
      ctx.strokeStyle = '#4ecdc4';
      ctx.lineWidth = 2;
      ctx.beginPath();
      ctx.arc(0, 0, player.radius + 5, 0, Math.PI * 2);
      ctx.stroke();
    }

    if (player.isCharging) {
      const chargePercent = Math.min(1, player.chargeTime / 2);
      ctx.strokeStyle = `rgba(255, 255, 0, ${chargePercent})`;
      ctx.lineWidth = 3;
      ctx.beginPath();
      ctx.arc(0, 0, player.radius + 10, -Math.PI / 2, -Math.PI / 2 + chargePercent * Math.PI * 2);
      ctx.stroke();
    }

    ctx.fillStyle = '#fff';
    ctx.font = '12px sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText(player.name, 0, -25);

    ctx.restore();
  };

  const drawBoss = (ctx, boss) => {
    ctx.save();
    ctx.translate(boss.position.x, boss.position.y);

    if (boss.isEnraged) {
      ctx.shadowColor = '#ff0000';
      ctx.shadowBlur = 20;
    }

    ctx.fillStyle = boss.color;
    ctx.beginPath();
    ctx.arc(0, 0, boss.radius, 0, Math.PI * 2);
    ctx.fill();

    ctx.fillStyle = '#fff';
    ctx.beginPath();
    ctx.arc(-15, -10, 8, 0, Math.PI * 2);
    ctx.arc(15, -10, 8, 0, Math.PI * 2);
    ctx.fill();

    ctx.fillStyle = '#000';
    ctx.beginPath();
    ctx.arc(-15, -10, 4, 0, Math.PI * 2);
    ctx.arc(15, -10, 4, 0, Math.PI * 2);
    ctx.fill();

    ctx.restore();

    const healthPercent = boss.health / boss.maxHealth;
    ctx.fillStyle = 'rgba(0, 0, 0, 0.5)';
    ctx.fillRect(CANVAS_WIDTH / 2 - 150, 20, 300, 20);
    ctx.fillStyle = boss.isEnraged ? '#ff0000' : '#4ade80';
    ctx.fillRect(CANVAS_WIDTH / 2 - 150, 20, 300 * healthPercent, 20);
    ctx.strokeStyle = '#fff';
    ctx.strokeRect(CANVAS_WIDTH / 2 - 150, 20, 300, 20);

    ctx.fillStyle = '#fff';
    ctx.font = '14px sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText(`${boss.name} - 阶段 ${boss.currentPhase + 1}/${boss.phases.length}`, CANVAS_WIDTH / 2, 55);

    if (boss.isEnraged) {
      ctx.fillStyle = '#ff0000';
      ctx.font = 'bold 16px sans-serif';
      ctx.fillText('⚠️ 狂暴状态 ⚠️', CANVAS_WIDTH / 2, 75);
    }
  };

  const drawShield = (ctx, shield) => {
    if (shield.destroyed) return;

    ctx.save();
    ctx.translate(shield.position.x, shield.position.y);

    ctx.fillStyle = '#8b5cf6';
    ctx.beginPath();
    ctx.arc(0, 0, shield.radius, 0, Math.PI * 2);
    ctx.fill();

    const healthPercent = shield.health / shield.maxHealth;
    ctx.fillStyle = 'rgba(0, 0, 0, 0.5)';
    ctx.fillRect(-15, -shield.radius - 10, 30, 6);
    ctx.fillStyle = '#4ade80';
    ctx.fillRect(-15, -shield.radius - 10, 30 * healthPercent, 6);

    ctx.restore();
  };

  const drawBullet = (ctx, bullet) => {
    ctx.fillStyle = bullet.color;
    ctx.beginPath();
    ctx.arc(bullet.position.x, bullet.position.y, bullet.radius, 0, Math.PI * 2);
    ctx.fill();

    if (bullet.isPlayer) {
      ctx.shadowColor = bullet.color;
      ctx.shadowBlur = 10;
      ctx.fill();
      ctx.shadowBlur = 0;
    }
  };

  const drawLaser = (ctx, laser) => {
    const endX = laser.startPos.x + laser.direction.x * 1500;
    const endY = laser.startPos.y + laser.direction.y * 1500;

    if (laser.isWarning) {
      ctx.strokeStyle = 'rgba(255, 0, 0, 0.5)';
      ctx.lineWidth = 2;
      ctx.setLineDash([10, 10]);
      ctx.beginPath();
      ctx.moveTo(laser.startPos.x, laser.startPos.y);
      ctx.lineTo(endX, endY);
      ctx.stroke();
      ctx.setLineDash([]);
    } else {
      const gradient = ctx.createLinearGradient(
        laser.startPos.x, laser.startPos.y,
        endX, endY
      );
      gradient.addColorStop(0, 'rgba(255, 0, 0, 0.8)');
      gradient.addColorStop(1, 'rgba(255, 200, 0, 0.6)');

      ctx.strokeStyle = gradient;
      ctx.lineWidth = laser.width;
      ctx.lineCap = 'round';
      ctx.beginPath();
      ctx.moveTo(laser.startPos.x, laser.startPos.y);
      ctx.lineTo(endX, endY);
      ctx.stroke();

      ctx.strokeStyle = 'rgba(255, 255, 255, 0.8)';
      ctx.lineWidth = laser.width * 0.3;
      ctx.beginPath();
      ctx.moveTo(laser.startPos.x, laser.startPos.y);
      ctx.lineTo(endX, endY);
      ctx.stroke();
    }
  };

  const drawPowerUp = (ctx, powerUp) => {
    const colors = {
      fire: '#f97316',
      shield: '#4ecdc4',
      bomb: '#ef4444',
      magnet: '#8b5cf6',
      health: '#22c55e',
    };

    const icons = {
      fire: '🔥',
      shield: '🛡️',
      bomb: '💣',
      magnet: '🧲',
      health: '❤️',
    };

    ctx.fillStyle = colors[powerUp.type] || '#fff';
    ctx.beginPath();
    ctx.arc(powerUp.position.x, powerUp.position.y, powerUp.radius, 0, Math.PI * 2);
    ctx.fill();

    ctx.font = '16px sans-serif';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    ctx.fillText(icons[powerUp.type] || '?', powerUp.position.x, powerUp.position.y);

    if (powerUp.lifeTime < 2) {
      ctx.globalAlpha = Math.sin(Date.now() * 0.01) * 0.5 + 0.5;
      ctx.strokeStyle = '#fff';
      ctx.lineWidth = 2;
      ctx.beginPath();
      ctx.arc(powerUp.position.x, powerUp.position.y, powerUp.radius + 3, 0, Math.PI * 2);
      ctx.stroke();
      ctx.globalAlpha = 1;
    }
  };

  const drawUI = (ctx, state) => {
    ctx.fillStyle = '#fff';
    ctx.font = '14px monospace';
    ctx.textAlign = 'left';
    ctx.fillText(`FPS: ${fpsRef.current}`, 10, 20);

    if (state.players && playerIdRef.current) {
      const player = state.players[playerIdRef.current];
      if (player) {
        ctx.fillText(`分数: ${player.score}`, 10, 40);
        ctx.fillText(`连击: ${player.combo} (x${player.comboMultiplier.toFixed(1)})`, 10, 60);

        ctx.fillText('生命:', 10, 80);
        for (let i = 0; i < player.lives; i++) {
          ctx.fillText('❤️', 60 + i * 25, 80);
        }

        ctx.fillText(`炸弹: ${state.bombCount || 0}`, 10, 100);

        if (player.powerUpTimer > 0) {
          ctx.fillStyle = '#f97316';
          ctx.fillText(`火力升级: ${player.powerUpTimer.toFixed(1)}s`, 10, 120);
        }
        if (player.magnetTimer > 0) {
          ctx.fillStyle = '#8b5cf6';
          ctx.fillText(`磁铁: ${player.magnetTimer.toFixed(1)}s`, 10, 140);
        }
        if (player.hasShield) {
          ctx.fillStyle = '#4ecdc4';
          ctx.fillText('护盾: 激活', 10, 160);
        }
      }
    }

    const playerList = Object.values(state.players || {});
    ctx.textAlign = 'right';
    ctx.fillStyle = 'rgba(255, 255, 255, 0.7)';
    playerList.forEach((p, i) => {
      const status = p.isAlive ? '' : ' (阵亡)';
      ctx.fillText(`${p.name}: ${p.score}${status}`, CANVAS_WIDTH - 10, 20 + i * 20);
    });

    if (state.state === 'waiting') {
      ctx.fillStyle = 'rgba(0, 0, 0, 0.7)';
      ctx.fillRect(0, 0, CANVAS_WIDTH, CANVAS_HEIGHT);
      ctx.fillStyle = '#fff';
      ctx.font = 'bold 32px sans-serif';
      ctx.textAlign = 'center';
      if (state.isSingleMode) {
        ctx.fillText('单人练习模式', CANVAS_WIDTH / 2, CANVAS_HEIGHT / 2 - 40);
        ctx.font = '18px sans-serif';
        ctx.fillText('正在准备...', CANVAS_WIDTH / 2, CANVAS_HEIGHT / 2);
      } else {
        ctx.fillText('等待中...', CANVAS_WIDTH / 2, CANVAS_HEIGHT / 2 - 40);
        ctx.font = '18px sans-serif';
        ctx.fillText(`玩家: ${playerList.length}/4`, CANVAS_WIDTH / 2, CANVAS_HEIGHT / 2);
        ctx.font = '16px sans-serif';
        ctx.fillText('按空格键开始游戏 (需要2-4名玩家)', CANVAS_WIDTH / 2, CANVAS_HEIGHT / 2 + 40);
        ctx.fillText(`房间号: ${state.id}`, CANVAS_WIDTH / 2, CANVAS_HEIGHT / 2 + 70);
      }
    }

    if (state.state === 'gameover') {
      ctx.fillStyle = 'rgba(0, 0, 0, 0.8)';
      ctx.fillRect(0, 0, CANVAS_WIDTH, CANVAS_HEIGHT);
      ctx.fillStyle = '#ef4444';
      ctx.font = 'bold 48px sans-serif';
      ctx.textAlign = 'center';
      ctx.fillText('游戏结束', CANVAS_WIDTH / 2, CANVAS_HEIGHT / 2 - 40);
      ctx.fillStyle = '#fff';
      ctx.font = '20px sans-serif';
      ctx.fillText('按ESC返回大厅', CANVAS_WIDTH / 2, CANVAS_HEIGHT / 2 + 20);
    }

    if (state.state === 'victory') {
      ctx.fillStyle = 'rgba(0, 0, 0, 0.8)';
      ctx.fillRect(0, 0, CANVAS_WIDTH, CANVAS_HEIGHT);
      ctx.fillStyle = '#4ade80';
      ctx.font = 'bold 48px sans-serif';
      ctx.textAlign = 'center';
      ctx.fillText('🎉 胜利! 🎉', CANVAS_WIDTH / 2, CANVAS_HEIGHT / 2 - 40);
      ctx.fillStyle = '#fff';
      ctx.font = '20px sans-serif';
      ctx.fillText('按ESC返回大厅', CANVAS_WIDTH / 2, CANVAS_HEIGHT / 2 + 20);
    }
  };

  useEffect(() => {
    const handleKeyDown = (e) => {
      if (e.key === 'Escape') {
        navigate('/');
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [navigate]);

  return (
    <div style={styles.container}>
      <canvas
        ref={canvasRef}
        width={CANVAS_WIDTH}
        height={CANVAS_HEIGHT}
        style={styles.canvas}
      />

      {showLowFpsWarning && (
        <div style={styles.warning}>
          ⚠️ 帧率较低，建议降低画质或关闭其他程序
        </div>
      )}

      {!connected && (
        <div style={styles.overlay}>
          <div style={styles.loading}>连接中...</div>
        </div>
      )}
    </div>
  );
}

const styles = {
  container: {
    position: 'relative',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
  },
  canvas: {
    border: '2px solid rgba(255, 255, 255, 0.3)',
    borderRadius: '8px',
    boxShadow: '0 0 30px rgba(102, 126, 234, 0.3)',
  },
  warning: {
    position: 'absolute',
    top: '10px',
    left: '50%',
    transform: 'translateX(-50%)',
    background: 'rgba(255, 0, 0, 0.8)',
    color: '#fff',
    padding: '8px 16px',
    borderRadius: '4px',
    fontSize: '14px',
  },
  overlay: {
    position: 'absolute',
    top: 0,
    left: 0,
    right: 0,
    bottom: 0,
    background: 'rgba(0, 0, 0, 0.7)',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
  },
  loading: {
    color: '#fff',
    fontSize: '24px',
  },
};

export default Game;
