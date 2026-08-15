import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';

function Leaderboard() {
  const [scores, setScores] = useState([]);
  const [loading, setLoading] = useState(true);
  const navigate = useNavigate();

  useEffect(() => {
    fetch('/leaderboard')
      .then(res => res.json())
      .then(data => {
        setScores(Array.isArray(data) ? data : []);
        setLoading(false);
      })
      .catch(() => {
        setScores([]);
        setLoading(false);
      });
  }, []);

  return (
    <div style={styles.container}>
      <div style={styles.card}>
        <h1 style={styles.title}>🏆 排行榜</h1>

        {loading ? (
          <div style={styles.loading}>加载中...</div>
        ) : scores.length === 0 ? (
          <div style={styles.empty}>暂无记录</div>
        ) : (
          <div style={styles.table}>
            <div style={styles.header}>
              <span style={styles.rankCol}>排名</span>
              <span style={styles.nameCol}>玩家</span>
              <span style={styles.scoreCol}>得分</span>
              <span style={styles.comboCol}>最高连击</span>
              <span style={styles.clearCol}>通关</span>
            </div>
            {scores.map((score, index) => (
              <div key={index} style={{
                ...styles.row,
                ...(index < 3 ? styles.topRow : {}),
              }}>
                <span style={styles.rankCol}>
                  {index === 0 && '🥇'}
                  {index === 1 && '🥈'}
                  {index === 2 && '🥉'}
                  {index >= 3 && `#${index + 1}`}
                </span>
                <span style={styles.nameCol}>{score.playerName}</span>
                <span style={styles.scoreCol}>{score.score.toLocaleString()}</span>
                <span style={styles.comboCol}>{score.maxCombo}</span>
                <span style={styles.clearCol}>
                  {score.cleared ? '✅' : '❌'}
                </span>
              </div>
            ))}
          </div>
        )}

        <button style={styles.button} onClick={() => navigate('/')}>
          返回大厅
        </button>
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
    minWidth: '500px',
    boxShadow: '0 8px 32px rgba(0, 0, 0, 0.3)',
    border: '1px solid rgba(255, 255, 255, 0.2)',
  },
  title: {
    color: '#fff',
    fontSize: '32px',
    marginBottom: '24px',
    textAlign: 'center',
  },
  loading: {
    color: '#fff',
    textAlign: 'center',
    padding: '40px',
  },
  empty: {
    color: 'rgba(255, 255, 255, 0.6)',
    textAlign: 'center',
    padding: '40px',
  },
  table: {
    marginBottom: '24px',
  },
  header: {
    display: 'flex',
    padding: '12px 16px',
    borderBottom: '1px solid rgba(255, 255, 255, 0.2)',
    color: 'rgba(255, 255, 255, 0.7)',
    fontSize: '14px',
    fontWeight: 'bold',
  },
  row: {
    display: 'flex',
    padding: '12px 16px',
    borderBottom: '1px solid rgba(255, 255, 255, 0.1)',
    color: '#fff',
    alignItems: 'center',
  },
  topRow: {
    background: 'rgba(255, 215, 0, 0.1)',
  },
  rankCol: {
    flex: 1,
    textAlign: 'center',
  },
  nameCol: {
    flex: 3,
  },
  scoreCol: {
    flex: 2,
    textAlign: 'right',
  },
  comboCol: {
    flex: 2,
    textAlign: 'center',
  },
  clearCol: {
    flex: 1,
    textAlign: 'center',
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
  },
};

export default Leaderboard;
