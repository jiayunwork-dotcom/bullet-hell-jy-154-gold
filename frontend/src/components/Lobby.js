import React from 'react';
import { useNavigate } from 'react-router-dom';

function Lobby({ playerName, setPlayerName, roomId, setRoomId, setIsSingleMode }) {
  const navigate = useNavigate();

  const handleStart = () => {
    if (!playerName.trim()) {
      alert('请输入玩家名称');
      return;
    }
    setIsSingleMode(false);
    navigate('/game');
  };

  const handleSinglePractice = () => {
    if (!playerName.trim()) {
      alert('请输入玩家名称');
      return;
    }
    setIsSingleMode(true);
    navigate('/game');
  };

  return (
    <div style={styles.container}>
      <div style={styles.card}>
        <h1 style={styles.title}>🎮 弹幕射击</h1>
        <p style={styles.subtitle}>多人合作挑战Boss</p>

        <div style={styles.formGroup}>
          <label style={styles.label}>玩家名称</label>
          <input
            type="text"
            style={styles.input}
            value={playerName}
            onChange={(e) => setPlayerName(e.target.value)}
            placeholder="输入你的名字"
            maxLength={12}
          />
        </div>

        <div style={styles.formGroup}>
          <label style={styles.label}>房间号 (可选)</label>
          <input
            type="text"
            style={styles.input}
            value={roomId}
            onChange={(e) => setRoomId(e.target.value)}
            placeholder="输入房间号加入，或留空创建新房间"
          />
        </div>

        <button style={styles.button} onClick={handleStart}>
          开始游戏 (多人模式)
        </button>

        <button
          style={{ ...styles.button, ...styles.singleButton }}
          onClick={handleSinglePractice}
        >
          单人练习
        </button>

        <button
          style={{ ...styles.button, ...styles.secondaryButton }}
          onClick={() => navigate('/leaderboard')}
        >
          查看排行榜
        </button>

        <div style={styles.controls}>
          <h3 style={styles.controlsTitle}>操作说明</h3>
          <div style={styles.controlItem}>
            <span style={styles.key}>WASD / 方向键</span>
            <span>移动飞机</span>
          </div>
          <div style={styles.controlItem}>
            <span style={styles.key}>J / Z</span>
            <span>普通射击 (按住连发)</span>
          </div>
          <div style={styles.controlItem}>
            <span style={styles.key}>K / X</span>
            <span>蓄力射击 (长按释放)</span>
          </div>
          <div style={styles.controlItem}>
            <span style={styles.key}>L / C</span>
            <span>释放炸弹</span>
          </div>
          <div style={styles.controlItem}>
            <span style={styles.key}>空格</span>
            <span>开始游戏 (房主)</span>
          </div>
        </div>
      </div>
    </div>
  );
}

const styles = {
  container: {
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    padding: '20px',
  },
  card: {
    background: 'rgba(255, 255, 255, 0.1)',
    backdropFilter: 'blur(10px)',
    borderRadius: '20px',
    padding: '40px',
    minWidth: '400px',
    boxShadow: '0 8px 32px rgba(0, 0, 0, 0.3)',
    border: '1px solid rgba(255, 255, 255, 0.2)',
  },
  title: {
    color: '#fff',
    fontSize: '36px',
    marginBottom: '8px',
    textAlign: 'center',
  },
  subtitle: {
    color: 'rgba(255, 255, 255, 0.7)',
    textAlign: 'center',
    marginBottom: '30px',
  },
  formGroup: {
    marginBottom: '20px',
  },
  label: {
    display: 'block',
    color: '#fff',
    marginBottom: '8px',
    fontSize: '14px',
  },
  input: {
    width: '100%',
    padding: '12px 16px',
    border: '1px solid rgba(255, 255, 255, 0.3)',
    borderRadius: '8px',
    background: 'rgba(255, 255, 255, 0.1)',
    color: '#fff',
    fontSize: '16px',
    outline: 'none',
    transition: 'border-color 0.3s',
  },
  button: {
    width: '100%',
    padding: '14px',
    border: 'none',
    borderRadius: '8px',
    background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
    color: '#fff',
    fontSize: '16px',
    fontWeight: 'bold',
    cursor: 'pointer',
    marginBottom: '12px',
    transition: 'transform 0.2s',
  },
  secondaryButton: {
    background: 'rgba(255, 255, 255, 0.2)',
  },
  singleButton: {
    background: 'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)',
  },
  controls: {
    marginTop: '30px',
    paddingTop: '20px',
    borderTop: '1px solid rgba(255, 255, 255, 0.2)',
  },
  controlsTitle: {
    color: '#fff',
    marginBottom: '12px',
    fontSize: '16px',
  },
  controlItem: {
    display: 'flex',
    justifyContent: 'space-between',
    padding: '6px 0',
    color: 'rgba(255, 255, 255, 0.8)',
    fontSize: '14px',
  },
  key: {
    background: 'rgba(255, 255, 255, 0.2)',
    padding: '2px 8px',
    borderRadius: '4px',
    fontFamily: 'monospace',
  },
};

export default Lobby;
