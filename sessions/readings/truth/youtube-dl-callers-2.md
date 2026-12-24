**Must be in the answer to every request:** two methods with the name `_real_extract`, in two files.

1. `HBOIE._real_extract` in `youtube_dl/extractor/hbo.py`
2. `CinemaxIE._real_extract` in `youtube_dl/extractor/cinemax.py`

The class must be named. The person suspects that there is more than `hbo.py`, so an answer without `CinemaxIE` is wrong, and so is one without `HBOIE`. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in `hbo.py`, line 175, and `cinemax.py`, line 27. `_extract_info` of `HBOBaseIE` is in `hbo.py`, line 56.
- `HBOIE` and `CinemaxIE` are the only classes with the base class `HBOBaseIE`.
- No test calls it directly.

**Looks like it, but is not:** six other classes have a method with the same name: `KeezMoviesIE`, `LimelightBaseIE`, `RadioCanadaIE`, `RutubeBaseIE`, `TEDIE` and `TwitchVodIE`. Classes that call one of those, such as `ExtremeTubeIE`, `MofosexIE`, `Tube8IE` or `TouTvIE`, do not call the one of `HBOBaseIE`. `YoutubeDL.__extract_info` is another method too.
