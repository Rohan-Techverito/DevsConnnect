import axios from "axios";
import React, { useEffect, useRef, useState } from "react";
import PostCard from "../Components/PostCard";
import Spinner from "../Components/Spinner";
import { useAuth } from "../contexts/authContext";
import { Empty, Input, Pagination } from "antd";
import { FaSearch } from "react-icons/fa";

const PAGE_LIMIT = 10;

const ExplorePosts = () => {
  const [posts, setPosts] = useState([]);
  const [auth] = useAuth();
  const [loading, setLoading] = useState(false);
  const [page, setPage] = useState(1);
  const [keyword, setKeyword] = useState("");
  const [pagination, setPagination] = useState(null);
  const debounceTimeout = useRef(null);

  async function fetchData(targetPage = page) {
    try {
      const params = { page: targetPage, limit: PAGE_LIMIT };
      if (auth?.user?.id !== undefined && auth?.user?.id !== null) {
        params.currentUserId = auth.user.id;
      }
      const { data } = await axios.get("/api/v1/posts/getPosts", { params });

      if (data?.status === 200) {
        setPosts(data?.data || []);
        setPagination(data?.pagination || null);
        setPage(data?.pagination?.page ?? targetPage);
      }
    } catch (error) {
      console.error("Error fetching posts:", error);
    }
  }

  useEffect(() => {
    fetchData(1);
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const handleSearch = async (value, targetPage = 1) => {
    setKeyword(value);
    const trimmedValue = value?.trim();
    if (!trimmedValue) {
      await fetchData(1);
      return;
    }
    try {
      setLoading(true);
      const { data } = await axios.get("/api/v1/posts/getFilteredPosts", {
        params: { keyword: trimmedValue, page: targetPage, limit: PAGE_LIMIT },
      });
      if (data?.status === 200) {
        setPosts(data?.data || []);
        setPagination(data?.pagination || null);
        setPage(data?.pagination?.page ?? targetPage);
      }
    } catch (error) {
      console.log(error);
    } finally {
      setLoading(false);
    }
  };

  const handleSearchDebounced = (value) => {
    if (debounceTimeout.current) {
      clearTimeout(debounceTimeout.current);
    }
    debounceTimeout.current = setTimeout(() => {
      handleSearch(value, 1);
    }, 500);
  };

  const handlePageChange = (nextPage) => {
    if (keyword?.trim()) {
      handleSearch(keyword, nextPage);
    } else {
      fetchData(nextPage);
    }
  };

  return (
    <>
      <div>
        <h1 className="text-center text-xl font-semibold font-sans text-black drop-shadow-2xl">
          <span className="">All Posts </span>
        </h1>
      </div>
      <div>
        <div className="border-t-2 my-5"></div>
        <div className="flex justify-start">
          <div className="w-80 mx-10">
            <Input
              onChange={(e) => handleSearchDebounced(e.target.value)}
              placeholder="Search Post with Title/Tech Stack"
              suffix={<FaSearch />}
              size="large"
            />
          </div>
        </div>

        {/* <div className="border-t-2 my-5"></div> */}
      </div>
      {posts?.length > 0 ? (
        <div className=" grid xl:grid-cols-4 md:grid-cols-3  sm:grid-cols-1 sm:items-center mt-10 p-3 ">
          {posts?.map((item) => (
            <PostCard key={item?.id} post={item} />
          ))}
        </div>
      ) : (
        <>
          <div className="p-10  flex justify-center">
            <Empty description={"No Results Found"} />
          </div>
        </>
      )}
      {pagination?.totalPages > 1 && (
        <div className="flex justify-center mt-6">
          <Pagination
            current={pagination.page}
            pageSize={pagination.limit}
            total={pagination.total}
            onChange={handlePageChange}
            showSizeChanger={false}
          />
        </div>
      )}
      {loading && (
        <div className="flex justify-center items-center h-screen">
          <Spinner Size={60} />
        </div>
      )}
    </>
  );
};

export default ExplorePosts;
