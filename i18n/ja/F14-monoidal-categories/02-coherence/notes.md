---
title: 注意事項
---

## 歴史

スタシェフは、パスまで、そしてパス間のパスまで関連付けられるプロダクトを使用して空間を研究しました。 1963 年に、彼はすべてのブラケット [@stasheff1963] の多面体を記述しました。同年、マクレーンは [@maclane1963natural] という単語を書き換えることでコヒーレンス定理を証明しました。彼の公理リストは今日のものよりも長かったが、第 1 章ではケリーがそれをどのように短縮したかを説明している。

エプスタインは 1966 年 [@epstein1966b] に関手のコヒーレンス定理を証明しました。モジュールエンド関手による @thm:mlch-strictification の証明は、編み込み圏 [@joyalstreet1993] に関する Joyal と Street の論文と、Etingof、Gelaki、Nikshych、Ostrik の本 [@etingof2015, Chapter 2] にあります。私たちはその本に従って 4 つのステップを実行しました。

## どこへ行くのか

ここから、このボリュームでは、@sec:mlch-coherence の規則に従って、括弧なしでテンソル積を記述します。第 3 章では射をストリング図として描きます。図にはブラケットもユニットも示されていませんが、@thm:mlch-coherence なのでこれは安全です。第 5 章では、形式的な射に交換写像が追加され、そこでは 2 つの射が等しいかどうかを平易な言葉で判断する必要がなくなりました。

@prop:mlch-skeletal は分類の開始点です。コサイクル $\omega$ は、すべての同型オブジェクトが等しくなったときにアソシエーターに残るものです。

## マスリブ

自由モノイド カテゴリは、Mathlib [@mathlib2026] の `FreeMonoidalCategory C` で、文字のタイプは `C` です。 @prop:mlch-free の関手 $\operatorname{ev}_X$ は `FreeMonoidalCategory.project` です。形式射は最大 1 つしか存在しないという定理は、インスタンス `FreeMonoidalCategory.subsingleton_hom` です。これは、単語とその標準形式の間の同型である `FreeMonoidalCategory.fullNormalizeIso` から推定されます。通常の形式では、@eq:mlch-normalize のように、左側にブラケットがあり、ユニットから始まります。ファイルによると、この証明は、証明アシスタントを使って書いた1996年のベイリンとディビエルの論文に従ったものであるという。

戦術は`monoidal`、`monoidal_nf`、`monoidal_coherence`です。関手 $\mathcal{C} \to \mathcal{C}$ のモノイド構造は `endofunctorMonoidalCategory` です。 Mathlib では、カテゴリ $\mathcal{E}(\mathcal{C})$、厳密化定理、または Isbell の例が見つかりませんでした。

## その他の書籍

[@maclane1998, Chapter VII] は書き換えと Isbell の例で証明しています。 [@etingof2015, Chapter 2] は、プリズムの絵による厳密化からコヒーレンス定理を導き出します。同じ章には、次数と共サイクルを持つ次元 $1$ の空間に対して、より大きなグループで構築された厳密なカテゴリがあります。
