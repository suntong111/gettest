# 海康 HCNetSDK 依赖说明

- `include/HCNetSDK.h` 来自用户提供的 `HCNetSDKV6.1.11.30` Linux x86-64 SDK，只用于 CGO 编译。
- 动态库体积较大且必须整套匹配，项目不复制单个 `.so` 冒充完整运行环境。
- 构建时设置 `HIKVISION_SDK_SOURCE` 指向完整 SDK 根目录；部署脚本会把同一套 `库文件`（包括 `HCNetSDKCom`）复制到独立 VDM 的 `lib/hikvision`。
- `libdarknet.so` 是 CUDA/Darknet 推理库，`libx264.so.161` 是 H.264 编码库，二者都不是语音对讲库，本项目不会把它们放入语音加载路径。
