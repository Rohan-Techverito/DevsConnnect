import React from "react";
import ReactDOM from "react-dom";
import "./index.css";
import App from "./App"; // Import your main App component here
import axios from "axios";
import { AuthProvider } from "./contexts/authContext";
import { ThemeProvider } from "./contexts/themeContext";

axios.defaults.baseURL = import.meta.env.VITE_REACT_APP_API;
ReactDOM.createRoot(document.getElementById("root")).render(
  <React.StrictMode>
    <ThemeProvider>
      <AuthProvider>
        <App />
      </AuthProvider>
    </ThemeProvider>
  </React.StrictMode>
);
