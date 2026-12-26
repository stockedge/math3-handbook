---
title: 注意事項
---

## 歴史

クルト・ゲーデルは 1938 年に、選択公理と一般化連続体仮説が他の公理 [@godel1938] と比較して一貫していると発表しました。完全な証拠は 1940 年 [@godel1940] に書籍として出版されました。そこで彼は、@exr:cstr-goedel-operations のように、有限数の操作を使用して構築可能なセットを構築します。

András Hajnal [@hajnal1956] と Azriel Lévy [@levy1960a] は、特定のセットに対する構築可能性を研究しました。 John Myhill と Dana Scott は、順序定義可能性に関する論文を 1971 年 [@myhillscott1971] に発表しました。同年、Kenneth McAloon はこの概念 [@mcaloon1971] に関する結果の一貫性を証明し、1974 年に彼は $\mathbf{HOD}$ を何度も [@mcaloon1974] を形成した場合に何が起こるかを研究しました。

## どこへ行くのか

第 3 章では、$\mathbf{L}$ の定義可能な適切な順序を 1 つ見つけ、$\mathbf{L}$ における GCH を証明します。 GCH の証明には、セクション 2.6 の文 $\sigma$ が使用されます。第 4 章の強制法のモデルは、$\mathbf{V} = \mathbf{L}$ のモデルから始まることがよくあります。 6.8 節では 2.8 節の順序数を伴う名前の考え方を仕方なくモデルに使用し、11 章では $\mathbf{L}(\mathbb{R})$ を検討します。大きな基数のボリューム F16 は、$\mathbf{L}$ よりも大きな内部モデルを扱います。

## その他の書籍

[@kunen2011, Section II.6] と [@jech2003, Chapter 13] は構築可能な宇宙を扱い、Jech の章では順序定義可能な集合も扱います。 [@devlin1984, Chapter II] という本では $\mathbf{L}$ をより詳細に研究しており、後の章ではさらに詳しく説明されています。

Mathlib には、`Set.Definable` および `Set.Definable₁` として定義可能なセットと、`ZFSet.vonNeumann` [@mathlib2026] としてステージ $V_\alpha$ があります。これら 2 つは、Leanにおける $L_\alpha$ の定義の出発点となります。
