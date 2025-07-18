from django.db.models import F
from django.http import HttpResponseRedirect, JsonResponse
from django.shortcuts import get_object_or_404, render
from django.urls import reverse
from django.utils import timezone
from django.views import generic
from django.conf import settings

from .models import Choice, Question
from .utils.mixin import RequireInternalTokenMixin


class IndexView(RequireInternalTokenMixin, generic.ListView):
    template_name = "polls/index.html"
    context_object_name = "latest_question_list"

    def get_queryset(self):
        return Question.objects.filter(pub_date__lte=timezone.now()).order_by("-pub_date")[:5]

    
    def render_to_response(self, context, **response_kwargs):
        fmt = self.request.GET.get("format", "").strip().lower()
        if fmt == "json" or self.request.headers.get("Accept") == "application/json":
            print("Returning JSON response")
            questions = [q.to_dict(include_choices=True) for q in context["latest_question_list"]]
            return JsonResponse({"latest_questions": questions}, safe=False)
        else:
            print("Returning HTML response")
            return super().render_to_response(context, **response_kwargs)




class DetailView(generic.DetailView):
    model = Question
    template_name = "polls/detail.html"

    def get_queryset(self):
        return Question.objects.filter(pub_date__lte=timezone.now())

    def render_to_response(self, context, **response_kwargs):
        if self.request.headers.get("Accept") == "application/json" or self.request.GET.get("format") == "json":
            return JsonResponse(context["question"].to_dict(include_choices=True))
        else:
            return super().render_to_response(context, **response_kwargs)


class ResultsView(generic.DetailView):
    model = Question
    template_name = "polls/results.html"

    def render_to_response(self, context, **response_kwargs):
        if self.request.headers.get("Accept") == "application/json" or self.request.GET.get("format") == "json":
            return JsonResponse(context["question"].to_dict(include_choices=True))
        else:
            return super().render_to_response(context, **response_kwargs)


def vote(request, question_id):
    question = get_object_or_404(Question, pk=question_id)
    try:
        selected_choice = question.choice_set.get(pk=request.POST["choice"])
    except (KeyError, Choice.DoesNotExist):
        if request.headers.get("Accept") == "application/json" or request.GET.get("format") == "json":
            return JsonResponse({"error": "You didn't select a valid choice."}, status=400)
        return render(request, "polls/detail.html", {
            "question": question,
            "error_message": "You didn't select a choice.",
        })
    else:
        selected_choice.votes = F("votes") + 1
        selected_choice.save()
        question.refresh_from_db()

        if request.headers.get("Accept") == "application/json" or request.GET.get("format") == "json":
            return JsonResponse({"success": True, "question": question.to_dict(include_choices=True)})

        return HttpResponseRedirect(reverse("polls:results", args=(question.id,)))
