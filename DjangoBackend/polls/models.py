import datetime
from django.utils import timezone
from django.db import models
from django.contrib import admin


class Question(models.Model):
    question_text = models.CharField(max_length=200)
    pub_date = models.DateTimeField("date published")

    def __str__(self):
        return self.question_text

    def to_dict(self, include_choices=False):
        data = {
            "id": self.id,
            "question_text": self.question_text,
            "pub_date": self.pub_date.isoformat(),
        }
        if include_choices:
            data["choices"] = [choice.to_dict() for choice in self.choice_set.all()]
        return data

    @admin.display(
        boolean=True,
        ordering="pub_date",
        description="Published recently?",
    )
    def was_published_recently(self):
        now = timezone.now()
        return now - datetime.timedelta(days=1) <= self.pub_date <= now


class Choice(models.Model):
    question = models.ForeignKey(Question, on_delete=models.CASCADE)
    choice_text = models.CharField(max_length=200)
    votes = models.IntegerField(default=0)

    def __str__(self):
        return self.choice_text

    def to_dict(self):
        return {
            "id": self.id,
            "choice_text": self.choice_text,
            "votes": self.votes,
        }
