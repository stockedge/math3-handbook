---
title: 注意事項
---

## 歴史

米田氏は 1960 年に $\operatorname{Ext}$ [@loregian2021] に関する論文でエンドとコエンドを使用しました。 Day は 1970 年に、対称モノイド閉カテゴリ [@day1970] で強化されたカテゴリの畳み込みを構築しました。イムとケリーは、1986 [@imkelly1986] でその普遍的な性質を証明しました。 Joyal は 1981 年に形式べき級数 [@joyal1981] の組み合わせ理論のために種を導入しました。

## どこへ行くのか

第 11 章では、関手 $\omega$ からベクトル空間への石炭数 $B$ を $\operatorname{Nat}(\omega, \omega \otimes V) \cong \operatorname{Hom}(B, V)$ で構築し、$B$ の積にはフビニの定理が使用されます。第 12 章では、@sec:cody-karoubi のような冪等の合計とイメージを追加して、$n$ の代わりに数値 $t$ を使用した $S_n$ の表現のようなカテゴリを構築します。

## マスリブ

Mathlib [@mathlib2026] には、エンドとコエンドが `end_` および `coend` として、エンベロープが `Idempotents.Karoubi` として、畳み込みが内部ホームを備えた `MonoidalCategory.DayConvolution` として、および `Profunctor` として含まれます。私たちが引用したバージョンでは、検索では @prop:cody-trace と @prop:cody-cauchy が見つかりませんでした。 `DayFunctor` のファイルには、@thm:cody-day-universal のユニバーサル プロパティがまだ実行されていないことがリストされています。

## その他の書籍

[@maclane1998, Chapters IX and X] にはエンド、フビニの定理、および Kan 拡張があります。 [@loregian2021] は微積分に関する完全な本で、第 5 章に前関関数が含まれています。[@riehl2016, Chapter 6] は、極限と限界から Kan 拡張を構築します。
