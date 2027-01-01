class TftError(Exception):
    pass


class UpstreamError(TftError):
    pass


class ParamError(TftError):
    pass


class AccessRestrictedError(TftError):
    pass


class NotFoundError(TftError):
    pass
