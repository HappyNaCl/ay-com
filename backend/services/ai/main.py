
import pickle
from flask import Flask, request, jsonify
from nltk.tokenize import word_tokenize
from nltk.corpus import stopwords
from nltk.stem import SnowballStemmer
import string
import contractions
import spacy
import numpy as np
from gensim.models import Word2Vec

with open('model.pkl', 'rb') as f:
    model = pickle.load(f)


w2v_model = Word2Vec.load("./w2v.model")

with open('vectorizer.pkl', 'rb') as f:
    vectorizer = pickle.load(f)

def get_avg_w2v_vector(tokens):
    vectors = [w2v_model.wv[token] for token in tokens if token in w2v_model.wv]
    return np.mean(vectors, axis=0) if vectors else np.zeros(w2v_model.vector_size)

app = Flask(__name__)

spacy_nlp = spacy.load("en_core_web_sm")
stopwords = set(stopwords.words('english'))
punctuations = set(string.punctuation)
stemmer = SnowballStemmer('english')


def preprocess(text):
    text = text.lower()
    no_contractions = contractions.fix(text)
    tokens = word_tokenize(no_contractions)
    tokens = [token for token in tokens if token not in punctuations]
    tokens = [token for token in tokens if token not in stopwords]
    clean_text = ' '.join(tokens)

    doc = spacy_nlp(clean_text)
    lemmatized_tokens = [token.lemma_ for token in doc if not token.is_punct and not token.is_space]

    w2v_vector = get_avg_w2v_vector(lemmatized_tokens).reshape(1, -1)

    bigrams = vectorizer.transform([text]).toarray()

    X = np.hstack([w2v_vector, bigrams])
    return X



@app.route('/predict', methods=['POST'])
def predict():
    data = request.get_json()
    if not data or 'text' not in data:
        return jsonify({'error': 'Missing text'}), 400

    text = data['text']

    features = preprocess(text)
    prediction = model.predict(features)

    return jsonify({'prediction': int(prediction)})

if __name__ == '__main__':
    app.run(host="0.0.0.0", debug=True, port=8032)
