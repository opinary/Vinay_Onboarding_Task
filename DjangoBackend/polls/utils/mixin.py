# utils/mixins.py
from django.http import HttpResponseForbidden
from django.conf import settings

class RequireInternalTokenMixin:
    def dispatch(self, request, *args, **kwargs):
        token = request.headers.get("X-Internal-Token")
        if token != settings.INTERNAL_API_TOKEN:
            return HttpResponseForbidden("Forbidden: Invalid token")
        return super().dispatch(request, *args, **kwargs)
