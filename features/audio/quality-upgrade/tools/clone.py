import sys
import numpy as np
import torch
from holos.models import VoiceEncoder

encoder = VoiceEncoder("patriotyk/HolosTTS", device="cpu")
for ref, out in zip(sys.argv[1::2], sys.argv[2::2]):
    with torch.inference_mode():
        voice = encoder(ref)
    np.save(out, voice.squeeze().cpu().numpy().astype(np.float32))
    print(out, voice.shape)
