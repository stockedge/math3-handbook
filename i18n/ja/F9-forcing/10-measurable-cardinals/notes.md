---
title: 注意事項
---

## 歴史

セクション 10.1 の質問は Stefan Banach からのものです。スタニスワフ ウラムの 1930 年の論文はこれで始まり、$\omega_1$ [@ulam1930] の答えとなる行列が含まれています。長い間、最初のアクセス不可能な基数が測定可能であるかどうかは誰も知りませんでした。その答えは、William Hanf [@hanf1964]、H. Jerome Keisler および Alfred Tarski [@keislertarski1964] の研究にある、無限に長い式の論理から得られました。セクション 10.5 の証明は現代のものです。

デイナ・スコットは 1961 年 [@scott1961] に全宇宙の超大国を掌握しました。 Haim Gaifman は、集合論のモデルの埋め込みとその反復 [@gaifman1974] を研究しました。 Frederick Rowbottom は分配定理を証明し、可測基数 [@rowbottom1971] が存在する場合、$\mathbf{L}$ は可算多くの実数しか持たないことを示しました。 Jack Silver は、$\mathbf{L}$ [@silver1971] の識別できないものを発見しました。小さな強制法に関する定理は Azriel Lévy と Robert Solovay の [@levysolovay1967] から、はしごの頂上の壁は Kenneth Kunen からのものです。 2 つの新しい主題は、W. Hugh Woodin [@woodin2017] の Ultimate L と、ウルトラパワーを相互に比較する Gabriel Goldberg の Ultrapower Axiom です。

## どこへ行くのか

セクション 11.9 では、通常の限外フィルターとセクション 10.3 の分配定理を使用して、分析ゲームが決定されることを示します。ボリューム F16 では、$0^\#$、測定可能な基数を含む内部モデル、およびその上の基数を扱います。次に、@exr:msbl-l-of-u が最初のステップです。

## その他の書籍

[@kanamori2003, Sections 2, 5 and 7 to 9] という本は大型枢機卿に関する標準的なテキストであり、彼らの歴史も語られています。 [@jech2003, Chapters 10, 17 and 18] の章では、測定可能な基数、ウルトラパワー、および $0^\#$ を扱います。

Mathlib には、`Ultrafilter` としてウルトラフィルターがあり、$\kappa$ 未満の交差で閉じられたフィルターとして `CardinalInterFilter` があり、アクセスできない基数として `Cardinal.IsInaccessible` [@mathlib2026] があります。したがって、可測基数の定義は 1 行で記述できます。その中には測定可能な基数もスコットの定理も見つかりませんでした。
