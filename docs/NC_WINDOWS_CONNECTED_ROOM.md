# Windows connected unicast room candidate

Based on 752e549feb94afa17755a65daf09cc89bd9235cb (NC-M4).
Battle EX G3's two native Windows peers successfully bound their
addresses but timed out on TCP in a custom unicast room using a /32
address plus exact host routes. The previously verified Warcraft III
discovery profile used a connected /24. This is a plausible OS route
difference, not a confirmed root cause from the earlier run.

Trusted product code may now explicitly set WindowsRoomCIDR to the
canonical private /24 containing the signed local and peer addresses.
This route-only option requires a native Windows unicast room, no
discovery, Ethernet, exports, exits, external adapters, or peers outside
the room. It is not configurable via JSON. The whole connected subnet
is checked against non-default routes before creation and again before
configuration. Underlay endpoints and ICE candidates are excluded from
the room prefix. The existing owned address cleanup is retained. Peer
AllowedIPs and packet guard remain exact /32s; unknown hosts and
broadcast are not granted packet access. All other modes retain their
previous behavior. No production rollout or real-game certification.
