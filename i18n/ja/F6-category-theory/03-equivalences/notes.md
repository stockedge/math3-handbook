---
title: 注意事項
---

## 歴史

1945 年にアイレンバーグとマクレーンによる圏に関する最初の論文では、すでに @def:eqv-isomorphism [@eilenbergmaclane1945] の圏の同型が示されていました。空間とその二重双対などの自然同型の例には、単語なしの @sec:eqv-duality の双対性が含まれていました。自然同型までのみ逆関数となる関手を持つ同値の概念は、ホモロジー代数と層の圏が成長するにつれて、その後数年に使用されるようになりました。マクレーンの著書 [@maclane1998] には、@thm:eqv-criterion の基準と現代の形の骸骨が示されています。

二元性は圏よりも古いものです。ストーンは 1936 年にすべてのブール代数が集合の代数であることを証明し、@exr:eqv-stone [@stone1936] のようにブール代数をリングとして研究しました。 1937 年に、彼は表現の空間、つまり閉集合と開集合をベースとしたコンパクトなハウスドルフ空間 [@stone1937] を説明しました。関数の代数に関するゲルファントの二重性と、アーベル群に関するポントリャギンの二重性は、同じ年に生まれました。この章の文言では、これらの結果はそれぞれ二重等価です。森田は 1958 年に、@exr:eqv-morita のように、2 つのリングが同型でなくてもモジュールの同等のカテゴリを持つことができることを示しました。

## どこへ行くのか

今後、同等である 2 つの圏は同じものとしてカウントされ、同等性が保たれていれば構築は良好となります。第 4 章では、米田補題を証明します。これは、すべての圏から関手の圏に完全に忠実な関手を与えるため、すべての圏は関手圏の完全なサブ圏と等価です。第 5 章では制限を定義し、@prop:eqv-preserves はその制限を拡張します。第 6 章では随伴関手について定義しており、等価性は随伴の特殊なケースです。第 13 章では、この章の Mathlib 名を説明します。

パッケージ `equiv` は、有限カテゴリのオブジェクトをクラスに分類し、スケルトンを構築し、関手が @thm:eqv-criterion の 2 つの条件を満たすかどうかを判断します。これにより、@thm:eqv-criterion の基準は有限計算になります。

Mathlib [@mathlib2026] では、構造体 `CategoryTheory.Equivalence` が等価であり、`C ≌ D` と書きます。これは、関手、逆関数、および自然同型 `unitIso : 𝟭 C ≅ functor ⋙ inverse` と `counitIso` (@def:eqv-equivalence の $\eta$ と $\varepsilon$) を保持します。また、それらを結び付ける三角法則も成り立つため、Mathlib の同値は随伴同値であり、これは第 6 章の付属同値に付属する概念です。$\varepsilon$ を変更すると、すべての同値が随伴同値になるため、何も失われません。 @prop:eqv-inverse および @prop:eqv-compose と同様に、逆等価は `Equivalence.symm` で、複合は `Equivalence.trans` です。クラス `Functor.IsEquivalence` は、関手が忠実で完全であり、同型まで各オブジェクトに到達し、`Functor.asEquivalence` は @thm:eqv-criterion と同様に、そこから構造を構築することを示します。 2 番目の条件は `Functor.EssSurj` です。スケルトン圏は`CategoryTheory.Skeletal`、スケルトンは`skeletonEquivalence : Skeleton C ≌ C`付きの`CategoryTheory.Skeleton`、プレオーダーのスケルトンは`ThinSkeleton`です。 @ex:eqv-isomorphisms の反対の同型は `opOpEquivalence : Cᵒᵖᵒᵖ ≌ C` です。

## その他の書籍

[@maclane1998, Section IV.4] は等価性を定義し、基準を証明し、スケルトンについて説明します。 [@riehl2016, Chapter 1] は、行列と空間の等価性を含む多くの例で等価性を扱います。 [@leinster2014, Chapter 1] には演習付きの初級アカウントがあります。 [@andersonfuller1992] は、@exr:eqv-morita の森田理論の標準ソースです。
