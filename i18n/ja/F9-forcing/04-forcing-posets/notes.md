---
title: 注意事項
---

## 歴史

ポール・コーエンは1963年[@cohen1963; @cohen1964]に強制法行為を発見した。彼は可算モデルから始めて、新しいセットの各ステートメントを決定する一連のより強力な有限条件を構築しました。 Robert Solovay は同年に、この方法が互換性のない要素と密な集合を含むあらゆる半順序に対して機能することを発見しました。その後、彼は汎用フィルターを使用しました。このアイデアは Azriel Lévy [@kanamori2008] の功績とされています。ジョゼフ・ショーンフィールドは、1967 年 [@shoenfield1971] にロサンゼルスで開催された会議でこの形式の強制法を発表し、ほとんどの本が彼に従っています。

Helena Rasiowa と Roman Sikorski の補題はより古いものです。それは、1950 年の [@rasiowasikorski1950] における論理の完全性定理の証明に由来しています。 1965 年にソロベイは、完全なブール代数の要素をステートメントの値として使用することを考えました。 Dana Scott は、これが正則開集合の代数であると指摘し、二人とも [@kanamori2008; @scott1967] という手法を開発しました。 Petr Vopěnka とプラハでの彼のセミナーは、同様のアプローチ [@kanamori2008] を開発しました。

## どこへ行くのか

第 5 章では、拡張 $M[G]$ の要素に名前を付け、$G$ に関する各真の記述が何らかの $p \in G$ によって保証されていることを証明します。第 6 章では、連続体仮説に対して $\operatorname{Fn}(\omega_2^M \times \omega, 2)$ を使用します。第 8 章では、製品ごとにポーズセットを結合し、より大きな $\kappa$ に対して $\operatorname{Fn}(I, J, \kappa)$ を使用します。セクション 9.2 では、数えられるほど多くの密集合を満たすフィルターを求めています。

## その他の書籍

[@kunen2011, Chapters III and IV] と [@jech2003, Chapter 14] は同じ主題を扱い、Jech はブール代数について詳しく説明します。 [@weaver2014] は、他の分野の数学者向けの短い入門書です。

Mathlib には、Rasiowa と Sikorski の補題が `Order.cofinal_meets_idealOfCofinals` を持つ `Order.idealOfCofinals` としてあり、Heyting 代数の $\neg \neg a = a$ を持つ要素が `Heyting.Regular` [@mathlib2026] としてあります。
