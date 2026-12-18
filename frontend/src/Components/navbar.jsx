import { Avatar, Dropdown, Space } from "antd";
import { Link, useNavigate } from "react-router-dom";
import { PiUserListBold } from "react-icons/pi";
import { RiLogoutCircleLine } from "react-icons/ri";
import { useAuth } from "../contexts/authContext";
import { RiLoginCircleLine } from "react-icons/ri";
import { FaCompass } from "react-icons/fa";
import { IoMdArrowDropdown } from "react-icons/io";
import { IoIosPeople } from "react-icons/io";
import { FiMoon, FiSun } from "react-icons/fi";
import { useTheme } from "../contexts/themeContext";
const Navbar = () => {
  const navigate = useNavigate();
  const [auth, setAuth] = useAuth();
  const { isDark, toggleTheme } = useTheme();
  const items = [
    {
      label: <span className="font-semibold">Profile</span>,
      icon: <PiUserListBold size={25} className="my-3" />,
      onClick: () => {
        navigate("/myProfile");
      },
    },
    {
      label: <span className="font-semibold">LogOut</span>,
      icon: <RiLogoutCircleLine size={25} className="my-3" />,
      onClick: () => {
        navigate("/login");
        setAuth({ user: null, token: "" });
        localStorage.removeItem("auth");
      },
    },
  ];
  return (
    <>
      <div className="flex justify-between items-center  p-4 bg-indigo-500 rounded-sm shadow-sm shadow-gray-800 mb-4 border-b border-transparent dark:bg-slate-800 dark:border-slate-700 dark:shadow-slate-950/50 ">
        <Link to="/">
          <span className=" drop-shadow-3xl ">
            <span className="text-black dark:text-white font-bold text-2xl">
              {"Devs"}
            </span>
            <span className="text-white dark:text-indigo-200 font-mono font-extrabold text-2xl ">
              CONNECT
            </span>
          </span>
        </Link>
        <div className="flex items-center space-x-4">
          <Link
            to="/explorePosts"
            className="text-white dark:text-gray-100 text-lg flex items-center font-bold mb-0 "
          >
            {/* <BsFilePost size={35} /> */}
            <FaCompass size={35} />
            <p
              style={{ fontSize: "11px" }}
              className="text-white dark:text-gray-100 ml-1 hidden lg:flex "
            >
              EXPLORE
            </p>
          </Link>
          {auth?.user && (
            <Link
              className="text-white dark:text-gray-100 text-lg flex items-center font-bold mb-0 "
              to={"/discuss"}
            >
              <IoIosPeople
                className="text-white dark:text-gray-100"
                size={35}
              />
              <p
                style={{ fontSize: "11px" }}
                className="text-white dark:text-gray-100 ml-1 font-bold hidden lg:flex "
              >
                DISCUSS
              </p>
            </Link>
          )}
          {!auth?.user && (
            <Link
              to="/login"
              className="text-white dark:text-gray-100 text-sm flex items-center  font-bold  "
            >
              <RiLoginCircleLine className="mr-1" size={25} /> Login
            </Link>
          )}

          <button
            type="button"
            onClick={toggleTheme}
            aria-label="Toggle dark mode"
            aria-pressed={isDark}
            title={isDark ? "Switch to light mode" : "Switch to dark mode"}
            className="flex items-center justify-center rounded-full p-2 text-white hover:bg-white/20 focus:outline-none focus:ring-2 focus:ring-white/70 transition-colors dark:bg-slate-700 dark:hover:bg-slate-600"
          >
            {isDark ? <FiSun size={20} /> : <FiMoon size={20} />}
          </button>

          <Dropdown
            className="float-end mx-2 "
            menu={{
              items,
            }}
          >
            <a
              className="text-white dark:text-gray-100"
              onClick={(e) => e.preventDefault()}
            >
              <Space>
                <span
                  className="flex items-center hover:cursor-pointer "
                  // onClick={() => {
                  //   navigate("/profile");
                  // }}
                >
                  {/* <PiUserCircleFill fontSize={35} className="text-white" /> */}
                  {auth?.user && (
                    <>
                      <div>
                        <Avatar
                          className="mx-1 font-bold"
                          style={{
                            color: "#f56a00",
                            backgroundColor: "#fde3cf",
                            padding: "18px",
                            fontSize: "20px",
                          }}
                        >
                          {auth?.user?.name?.substring(0, 1).toUpperCase()}
                        </Avatar>
                      </div>
                    </>
                  )}
                  <p
                    style={{ fontSize: "12px" }}
                    className="text-white dark:text-gray-100 font-mono font-bold hidden lg:flex "
                  >
                    {auth &&
                      auth?.user?.name?.trim()?.split(" ")[0]?.toUpperCase()}
                  </p>
                  {auth && auth?.user && (
                    <IoMdArrowDropdown
                      className="text-white dark:text-gray-100"
                      size={18}
                    />
                  )}
                </span>
              </Space>
            </a>
          </Dropdown>
        </div>
      </div>
    </>
  );
};

export default Navbar;
