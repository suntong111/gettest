#ifndef WEBMIMS_VDM_HIKVISION_BRIDGE_H
#define WEBMIMS_VDM_HIKVISION_BRIDGE_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

int vdm_hik_init(const char *sdk_path);
void vdm_hik_cleanup(void);
int32_t vdm_hik_login(const char *ip, int port, const char *username, const char *password);
int vdm_hik_logout(int32_t user_id);
uint32_t vdm_hik_last_error(void);
int vdm_hik_audio_format(int32_t user_id, int *codec, int *sample_rate);
int32_t vdm_hik_start_voice(int32_t user_id, int channel, uintptr_t callback_id);
int vdm_hik_send_voice(int32_t voice_id, const unsigned char *data, uint32_t size);
int vdm_hik_stop_voice(int32_t voice_id);
int32_t vdm_hik_start_playback(int32_t user_id, int channel,
    int sy, int sm, int sd, int sh, int smin, int ss,
    int ey, int em, int ed, int eh, int emin, int es,
    uintptr_t callback_id);
int vdm_hik_stop_playback(int32_t playback_id);

#ifdef __cplusplus
}
#endif

#endif
