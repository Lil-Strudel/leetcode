const urls = new Map<string, string>();

const characterBank =
  "ABCDEFGHIJKLMNOPQURSTUVWXYZabcdefghijklmnopqurstuvwxyz1234567890";

function generateUniqueUrl() {
  let url = "https://tinyurl.com/";

  for (let i = 0; i < 7; i++) {
    url += characterBank[Math.floor(Math.random() * characterBank.length)];
  }

  if (urls.get(url)) return generateUniqueUrl();

  return url;
}

/**
 * Encodes a URL to a shortened URL.
 */
function encode(longUrl: string): string {
  const shortUrl = generateUniqueUrl();

  urls.set(shortUrl, longUrl);

  return shortUrl;
}

/**
 * Decodes a shortened URL to its original URL.
 */
function decode(shortUrl: string): string {
  const url = urls.get(shortUrl);
  if (!url) throw Error("invalid short url");

  return url;
}

/**
 * Your functions will be called as such:
 * decode(encode(strs));
 */
