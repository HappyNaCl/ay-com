FROM python:3.10-slim

WORKDIR /app

COPY . /app

RUN apt-get update && apt-get install -y \
    build-essential \
    && rm -rf /var/lib/apt/lists/*

RUN pip install --no-cache-dir -r requirements.txt

RUN python -m spacy download en_core_web_sm

RUN python -m nltk.downloader punkt_tab \
    && python -m nltk.downloader stopwords \
    && python -m nltk.downloader wordnet 

CMD ["python", "main.py"]