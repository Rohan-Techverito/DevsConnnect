import { BrowserRouter as Router, Routes, Route } from "react-router-dom";
import { Toaster } from "react-hot-toast";
import Navbar from "./Components/navbar";
import "./App.css";
import { useTheme } from "./contexts/themeContext";

import HomePage from "./Pages/homePage";
import Login from "./Pages/login";
import Register from "./Pages/register";
import UploadPost from "./Pages/uploadPost";
import PageNotFound from "./Pages/PageNotFound";
import ExplorePosts from "./Pages/explorePosts";
import DetailPost from "./Pages/DetailPost";
import UserProfile from "./Pages/userProfile";
import PrivateRoute from "./Components/Routes/Private";
import MyUploads from "./Pages/MyUploads";
import ContributionRequests from "./Pages/ContributionRequests";
import Discuss from "./Pages/Discuss";

function App() {
  const { isDark } = useTheme();

  return (
    <Router>
      <div className="App min-h-screen bg-white text-gray-900 transition-colors duration-300 dark:bg-slate-900 dark:text-gray-100">
        <Navbar />
        <div className="Content">
          <Routes>
            <Route path="/" element={<HomePage />} />
            <Route path="/login" element={<Login />} />
            <Route path="/register" element={<Register />} />
            <Route path="/createPost" element={<PrivateRoute />}>
              <Route path="" element={<UploadPost />} />
            </Route>
            <Route path="/" element={<PrivateRoute />}>
              <Route path="/myPosts" element={<MyUploads />} />
            </Route>
            <Route path="/" element={<PrivateRoute />}>
              <Route path="/myProfile" element={<UserProfile />} />
            </Route>
            <Route path="/" element={<PrivateRoute />}>
              <Route
                path="/contributionRequests"
                element={<ContributionRequests />}
              />
            </Route>
            <Route path="/" element={<PrivateRoute />}>
              <Route path="/discuss" element={<Discuss />} />
            </Route>
            <Route path="/explorePosts" element={<ExplorePosts />} />
            <Route path="/detailsPost/:id" element={<DetailPost />} />

            <Route path="*" element={<PageNotFound />} />
          </Routes>
        </div>
        <Toaster
          toastOptions={{
            style: isDark
              ? {
                  background: "#1e293b",
                  color: "#f8fafc",
                  border: "1px solid #334155",
                }
              : {
                  background: "#ffffff",
                  color: "#0f172a",
                  border: "1px solid #e2e8f0",
                },
          }}
        />
      </div>
    </Router>
  );
}

export default App;
