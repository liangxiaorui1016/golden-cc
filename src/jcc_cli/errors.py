"""项目错误类型。"""


class JccError(Exception):
    """可向用户直接展示的错误。"""


class UpstreamError(JccError):
    """上游返回异常（网络、HTTP 状态、业务码等）。"""


class NotFoundError(JccError):
    """请求的资源不存在。"""
