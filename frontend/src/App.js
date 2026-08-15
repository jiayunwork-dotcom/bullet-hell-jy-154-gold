import React, { useState } from 'react';
import { Routes, Route } from 'react-router-dom';
import Lobby from './components/Lobby';
import Game from './components/Game';
import Leaderboard from './components/Leaderboard';

function App() {
  const [playerName, setPlayerName] = useState('');
  const [roomId, setRoomId] = useState('');
  const [isSingleMode, setIsSingleMode] = useState(false);

  return (
    <div style={styles.app}>
      <Routes>
        <Route
          path="/"
          element={
            <Lobby
              playerName={playerName}
              setPlayerName={setPlayerName}
              roomId={roomId}
              setRoomId={setRoomId}
              setIsSingleMode={setIsSingleMode}
            />
          }
        />
        <Route
          path="/game"
          element={
            <Game
              playerName={playerName}
              roomId={roomId}
              isSingleMode={isSingleMode}
            />
          }
        />
        <Route
          path="/leaderboard"
          element={<Leaderboard />}
        />
      </Routes>
    </div>
  );
}

const styles = {
  app: {
    width: '100vw',
    height: '100vh',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
  },
};

export default App;
