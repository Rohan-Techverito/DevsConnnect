import { Button, Form, Input, Select, Tag, Upload } from "antd";
import { useEffect, useState } from "react";
import axios from "axios";
import toast from "react-hot-toast";
import { FaImage, FaUpload } from "react-icons/fa";
import { PlusOutlined } from "@ant-design/icons";
import { useAuth } from "../contexts/authContext";

const ALLOWED_IMAGE_TYPES = [
  "image/jpeg",
  "image/png",
  "image/webp",
  "image/gif",
];
const MAX_IMAGE_BYTES = 5 * 1024 * 1024;
const HTTP_URL_PATTERN = /^https?:\/\/.+/i;

const trimValue = (value) =>
  typeof value === "string" ? value.trim() : value;

const optionalUrlRules = (label) => [
  {
    validator: (_, value) => {
      const trimmed = typeof value === "string" ? value.trim() : "";
      if (!trimmed) return Promise.resolve();

      if (!HTTP_URL_PATTERN.test(trimmed)) {
        return Promise.reject(
          new Error(`${label} must start with http:// or https://`)
        );
      }

      try {
        const parsed = new URL(trimmed);
        if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
          throw new Error("Invalid protocol");
        }
        return Promise.resolve();
      } catch {
        return Promise.reject(new Error(`${label} must be a valid URL`));
      }
    },
  },
];

const UploadPost = () => {
  const [form] = Form.useForm();
  const [techList, setTechList] = useState([]);
  const [thumbnailImage, setThumbnailImage] = useState(null);
  const [previewImage, setPreviewImage] = useState(null);
  const [auth] = useAuth();

  useEffect(() => {
    return () => {
      if (previewImage) {
        URL.revokeObjectURL(previewImage);
      }
    };
  }, [previewImage]);

  const onFinish = async (values) => {
    const selectedFile =
      thumbnailImage || values?.thumbnailImage?.[0]?.originFileObj;

    if (!selectedFile) {
      form.setFields([
        { name: "thumbnailImage", errors: ["Please select a thumbnail image"] },
      ]);
      toast.error("Please select a thumbnail image");
      return;
    }

    try {
      const technologies = (
        techList.length > 0 ? techList : values?.technologiesUsed || []
      )
        .map((tech) => String(tech).trim())
        .filter(Boolean);

      const formData = new FormData();
      formData.append("Title", (values.Title || "").trim());
      formData.append("Description", (values.Description || "").trim());
      formData.append("gitHubLink", (values.gitHubLink || "").trim());
      formData.append("deployedLink", (values.deployedLink || "").trim());
      formData.append("demoVideoLink", (values.demoVideoLink || "").trim());
      formData.append("technologiesUsed", technologies.join(","));
      formData.append("userId", auth?.user?.id);
      formData.append("thumbnailImage", selectedFile);

      const result = await axios.post("/api/v1/posts/createPost", formData, {
        headers: {
          "Content-Type": "multipart/form-data",
        },
      });

      if (result?.data?.status === 200) {
        toast.success("Post uploaded");
        form.resetFields();
        setTechList([]);
        setThumbnailImage(null);
        if (previewImage) {
          URL.revokeObjectURL(previewImage);
        }
        setPreviewImage(null);
      }
    } catch (error) {
      const response = error?.response;
      const responseData = response?.data;

      if (response?.status === 400) {
        const fieldErrors =
          responseData?.errors && typeof responseData.errors === "object"
            ? responseData.errors
            : {};
        const messages = Object.values(fieldErrors).filter(Boolean);

        if (messages.length > 0) {
          messages.forEach((message) => toast.error(String(message)));
        } else {
          toast.error(responseData?.message || "Invalid input");
        }
      } else {
        toast.error(
          responseData?.message || "Failed to upload post. Please try again."
        );
      }
    }
  };

  const handleBeforeUpload = (file) => {
    if (!ALLOWED_IMAGE_TYPES.includes(file.type)) {
      toast.error("Thumbnail image must be a JPEG, PNG, WEBP or GIF image");
      return Upload.LIST_IGNORE;
    }

    if (file.size > MAX_IMAGE_BYTES) {
      toast.error("Thumbnail image must be 5 MB or smaller");
      return Upload.LIST_IGNORE;
    }

    const previewUrl = URL.createObjectURL(file);
    setThumbnailImage(file);
    setPreviewImage(previewUrl);
    form.setFields([
      {
        name: "thumbnailImage",
        value: [
          {
            uid: file.uid || `${file.name}-${Date.now()}`,
            name: file.name,
            status: "done",
          },
        ],
        errors: [],
      },
    ]);
    return false;
  };

  const tagColors = [
    "magenta",
    "red",
    "volcano",
    "orange",
    "gold",
    "lime",
    "green",
    "cyan",
    "blue",
    "geekblue",
    "purple",
  ];

  return (
    <>
      <div className="mt-6">
        <h1 className="text-center text-xl text-gray-900 font-bold font-mono">
          UPLOAD POST
        </h1>
        <div className=" mt-4 w-screen border-t-2 border-gray-400"></div>

        <Form
          form={form}
          layout="vertical"
          size="large"
          enctype="multipart/form-data"
          className="p-10"
          onFinish={onFinish}
          // className="flex justify-center items-center "
        >
          <div className="grid grid-cols-1 md:grid-cols-2 gap-8 p-8 bg-white rounded-lg shadow-lg">
            <div>
              <div className="flex flex-col items-center mb-8">
                <Form.Item
                  name="thumbnailImage"
                  valuePropName="fileList"
                  getValueFromEvent={(event) =>
                    Array.isArray(event) ? event : event?.fileList
                  }
                  rules={[
                    {
                      required: true,
                      type: "array",
                      min: 1,
                      message: "Please select a thumbnail image",
                    },
                  ]}
                >
                  <Upload
                    beforeUpload={handleBeforeUpload}
                    showUploadList={false}
                    maxCount={1}
                    className="drop-shadow-lg border-gray-100 "
                  >
                    {previewImage ? (
                      <img
                        src={previewImage}
                        alt="Thumbnail"
                        className="w-64 h-64 object-cover rounded-lg mb-4"
                      />
                    ) : (
                      <div className="w-64 h-64 flex items-center justify-center rounded-lg bg-gray-100 mb-4">
                        <PlusOutlined className="text-3xl text-gray-400" />
                      </div>
                    )}
                  </Upload>
                </Form.Item>
                <p className="text-gray-500">
                  <FaImage className="inline mr-2" />
                  Thumbnail Image
                </p>
              </div>
              <Form.Item
                label="Project Title"
                name={"Title"}
                rules={[
                  {
                    required: true,
                    whitespace: true,
                    message: "Project title is required",
                  },
                  {
                    transform: trimValue,
                    min: 3,
                    message: "Title must be at least 3 characters",
                  },
                  {
                    transform: trimValue,
                    max: 100,
                    message: "Title must be at most 100 characters",
                  },
                ]}
              >
                <Input placeholder="Enter title of your project" />
              </Form.Item>
              <Form.Item
                name={"technologiesUsed"}
                label="Technologies Used"
                rules={[
                  {
                    required: true,
                    message: "Select at least one technology",
                  },
                  {
                    validator: (_, value) => {
                      const technologies = Array.isArray(value)
                        ? value
                            .map((tech) => String(tech).trim())
                            .filter(Boolean)
                        : typeof value === "string"
                          ? value
                              .split(",")
                              .map((tech) => tech.trim())
                              .filter(Boolean)
                          : [];

                      if (technologies.length === 0) {
                        return Promise.reject(
                          new Error("Select at least one technology")
                        );
                      }
                      if (technologies.length > 20) {
                        return Promise.reject(
                          new Error("Select at most 20 technologies")
                        );
                      }
                      if (technologies.some((tech) => tech.length > 50)) {
                        return Promise.reject(
                          new Error(
                            "Each technology must be 50 characters or fewer"
                          )
                        );
                      }
                      return Promise.resolve();
                    },
                  },
                ]}
              >
                <Select
                  placeholder="Select the technologies used in your project"
                  mode="multiple"
                  showArrow
                  tagRender={(props) => (
                    <Tag
                      className="p-1 text-md m-2"
                      color={tagColors[props.value.length % tagColors.length]}
                      closable={true}
                      onClose={(event) => {
                        event.preventDefault();
                        const nextTechList = (
                          form.getFieldValue("technologiesUsed") || []
                        ).filter((tech) => tech !== props.value);
                        setTechList(nextTechList);
                        form.setFieldsValue({
                          technologiesUsed: nextTechList,
                        });
                      }}
                      style={{
                        marginRight: 3,
                      }}
                    >
                      {props.label}
                    </Tag>
                  )}
                  optionLabelProp="label"
                  options={[
                    { label: "REACT", value: "React" },
                    { label: "NODE.JS", value: "NODE.JS" },
                    { label: "EXPRESS", value: "EXPRESS" },
                    { label: "MONGODB", value: "MONGODB" },
                    { label: "SQL", value: "SQL" },
                    { label: "JAVASCRIPT", value: "JAVASCRIPT" },
                    { label: "HTML", value: "HTML" },
                    { label: "CSS", value: "CSS" },
                    { label: "PYTHON", value: "PYTHON" },
                    { label: "DJANGO", value: "DJANGO" },
                    { label: "FLASK", value: "FLASK" },
                    { label: "JAVA", value: "JAVA" },
                    { label: "SPRING BOOT", value: "SPRING BOOT" },
                    { label: "C++", value: "C++" },
                    { label: "C#", value: "C#" },
                    { label: ".NET", value: ".NET" },
                    { label: "RUBY", value: "RUBY" },
                    { label: "RUBY ON RAILS", value: "RUBY ON RAILS" },
                    { label: "PHP", value: "PHP" },
                    { label: "LARAVEL", value: "LARAVEL" },
                    { label: "SWIFT", value: "SWIFT" },
                    { label: "KOTLIN", value: "KOTLIN" },
                    { label: "FLUTTER", value: "FLUTTER" },
                    { label: "REACT NATIVE", value: "REACT NATIVE" },
                    { label: "ANGULAR", value: "ANGULAR" },
                    { label: "VUE.JS", value: "VUE.JS" },
                  ]}
                  onChange={(value) => setTechList(value)}
                />
              </Form.Item>
            </div>
            <div>
              <Form.Item
                label="Project Description"
                name="Description"
                rules={[
                  {
                    required: true,
                    whitespace: true,
                    message: "Project description is required",
                  },
                  {
                    transform: trimValue,
                    min: 10,
                    message: "Description must be at least 10 characters",
                  },
                  {
                    transform: trimValue,
                    max: 1000,
                    message: "Description must be at most 1000 characters",
                  },
                ]}
              >
                <Input.TextArea
                  placeholder="Describe in short what your project is about..."
                  rows={5}
                />
              </Form.Item>

              <Form.Item
                label="Deployed URL (if available)"
                name={"deployedLink"}
                rules={optionalUrlRules("Deployed URL")}
              >
                <Input placeholder="Paste URL of your project deployed " />
              </Form.Item>
              <Form.Item
                label="Demo Video URL"
                name={"demoVideoLink"}
                rules={optionalUrlRules("Demo video URL")}
              >
                <Input placeholder="Do you have Demo Video?" />
              </Form.Item>
              <Form.Item
                label="GitHub Repository URL"
                name={"gitHubLink"}
                rules={[
                  {
                    required: true,
                    whitespace: true,
                    message: "GitHub repository URL is required",
                  },
                  {
                    transform: trimValue,
                    type: "url",
                    message: "Please enter a valid URL",
                  },
                  {
                    transform: trimValue,
                    pattern: /^https?:\/\//i,
                    message: "URL must start with http:// or https://",
                  },
                ]}
              >
                <Input placeholder="Paste your GitHub repository URL" />
              </Form.Item>
              <Form.Item className="my-6 flex justify-center py-4 ">
                <Button
                  htmlType="submit"
                  className="bg-blue-600 text-white hover:bg-blue-400  "
                  icon={<FaUpload className="mr-2" />}
                >
                  Post Project
                </Button>
              </Form.Item>
            </div>
          </div>
        </Form>
      </div>
    </>
  );
};

export default UploadPost;
