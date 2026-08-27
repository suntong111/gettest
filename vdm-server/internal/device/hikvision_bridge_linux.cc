//go:build linux && cgo && hikvision

#include "hikvision_bridge.h"
#include <HCNetSDK.h>
#include <stdio.h>
#include <string.h>

extern "C" void goHikVoiceCallback(uintptr_t callback_id, char *data, uint32_t size, unsigned char audio_flag);
extern "C" void goHikPlaybackCallback(uintptr_t callback_id, unsigned char *data, uint32_t size, uint32_t data_type);

static void CALLBACK vdm_voice_callback(LONG handle, char *data, DWORD size, BYTE audio_flag, void *user) {
    (void)handle;
    goHikVoiceCallback((uintptr_t)user, data, size, audio_flag);
}

static void CALLBACK vdm_playback_callback(LONG handle, DWORD data_type, BYTE *data, DWORD size, void *user) {
    (void)handle;
    goHikPlaybackCallback((uintptr_t)user, data, size, data_type);
}

int vdm_hik_init(const char *sdk_path) {
    if (sdk_path != NULL && sdk_path[0] != '\0') {
        NET_DVR_LOCAL_SDK_PATH local_path;
        memset(&local_path, 0, sizeof(local_path));
        snprintf(local_path.sPath, sizeof(local_path.sPath), "%s", sdk_path);
        if (!NET_DVR_SetSDKInitCfg(NET_SDK_INIT_CFG_SDK_PATH, &local_path)) {
            return 0;
        }

        char crypto_path[NET_SDK_MAX_FILE_PATH];
        char ssl_path[NET_SDK_MAX_FILE_PATH];
        snprintf(crypto_path, sizeof(crypto_path), "%s/libcrypto.so.3", sdk_path);
        snprintf(ssl_path, sizeof(ssl_path), "%s/libssl.so.3", sdk_path);
        if (!NET_DVR_SetSDKInitCfg(NET_SDK_INIT_CFG_LIBEAY_PATH, crypto_path) ||
            !NET_DVR_SetSDKInitCfg(NET_SDK_INIT_CFG_SSLEAY_PATH, ssl_path)) {
            return 0;
        }
    }
    return NET_DVR_Init();
}

void vdm_hik_cleanup(void) {
    NET_DVR_Cleanup();
}

int32_t vdm_hik_login(const char *ip, int port, const char *username, const char *password) {
    NET_DVR_USER_LOGIN_INFO login;
    NET_DVR_DEVICEINFO_V40 info;
    memset(&login, 0, sizeof(login));
    memset(&info, 0, sizeof(info));
    snprintf(login.sDeviceAddress, sizeof(login.sDeviceAddress), "%s", ip);
    snprintf(login.sUserName, sizeof(login.sUserName), "%s", username);
    snprintf(login.sPassword, sizeof(login.sPassword), "%s", password);
    login.wPort = (WORD)port;
    login.bUseAsynLogin = FALSE;
    return (int32_t)NET_DVR_Login_V40(&login, &info);
}

int vdm_hik_logout(int32_t user_id) {
    return NET_DVR_Logout_V30((LONG)user_id);
}

uint32_t vdm_hik_last_error(void) {
    return NET_DVR_GetLastError();
}

int vdm_hik_audio_format(int32_t user_id, int *codec, int *sample_rate) {
    NET_DVR_COMPRESSION_AUDIO audio;
    memset(&audio, 0, sizeof(audio));
    if (!NET_DVR_GetCurrentAudioCompress((LONG)user_id, &audio)) {
        return 0;
    }
    *codec = audio.byAudioEncType;
    *sample_rate = audio.byAudioSamplingRate;
    return 1;
}

int32_t vdm_hik_start_voice(int32_t user_id, int channel, uintptr_t callback_id) {
    return (int32_t)NET_DVR_StartVoiceCom_MR_V30((LONG)user_id, (DWORD)channel,
        vdm_voice_callback, (void *)callback_id);
}

int vdm_hik_send_voice(int32_t voice_id, const unsigned char *data, uint32_t size) {
    return NET_DVR_VoiceComSendData((LONG)voice_id, (char *)data, (DWORD)size);
}

int vdm_hik_stop_voice(int32_t voice_id) {
    return NET_DVR_StopVoiceCom((LONG)voice_id);
}

int32_t vdm_hik_start_playback(int32_t user_id, int channel,
    int sy, int sm, int sd, int sh, int smin, int ss,
    int ey, int em, int ed, int eh, int emin, int es,
    uintptr_t callback_id) {
    NET_DVR_VOD_PARA vod;
    memset(&vod, 0, sizeof(vod));
    vod.dwSize = sizeof(vod);
    vod.struIDInfo.dwSize = sizeof(vod.struIDInfo);
    vod.struIDInfo.dwChannel = (DWORD)channel;
    vod.struBeginTime.dwYear = (DWORD)sy;
    vod.struBeginTime.dwMonth = (DWORD)sm;
    vod.struBeginTime.dwDay = (DWORD)sd;
    vod.struBeginTime.dwHour = (DWORD)sh;
    vod.struBeginTime.dwMinute = (DWORD)smin;
    vod.struBeginTime.dwSecond = (DWORD)ss;
    vod.struEndTime.dwYear = (DWORD)ey;
    vod.struEndTime.dwMonth = (DWORD)em;
    vod.struEndTime.dwDay = (DWORD)ed;
    vod.struEndTime.dwHour = (DWORD)eh;
    vod.struEndTime.dwMinute = (DWORD)emin;
    vod.struEndTime.dwSecond = (DWORD)es;
    vod.hWnd = 0;

    LONG handle = NET_DVR_PlayBackByTime_V40((LONG)user_id, &vod);
    if (handle < 0) {
        return -1;
    }
    if (!NET_DVR_SetPlayDataCallBack_V40(handle, vdm_playback_callback, (void *)callback_id)) {
        NET_DVR_StopPlayBack(handle);
        return -1;
    }
    DWORD output = 0;
    if (!NET_DVR_PlayBackControl(handle, NET_DVR_PLAYSTART, 0, &output)) {
        NET_DVR_StopPlayBack(handle);
        return -1;
    }
    return (int32_t)handle;
}

int vdm_hik_stop_playback(int32_t playback_id) {
    return NET_DVR_StopPlayBack((LONG)playback_id);
}
