---
title: 概要
---

- 最終オブジェクトは各オブジェクトからの射を 1 つだけ持ち、初期オブジェクトは各オブジェクトに対して射を 1 つだけ持ちます。 2 つの終端オブジェクトは、ちょうど 1 つの同型 (@prop:lim-terminal-unique) によって同型です。
- $X$ と $Y$ の積は、射影のすべてのペアが一意に因数分解される 2 つの射影を持つオブジェクトであり、余積は双対 (@def:lim-product) です。積は、集合、グループ、リング、空間の直接積です。余積は、素和集合、アーベル群の直接和、および群の自由積 (@ex:lim-coproducts) です。
- $f, g \colon X \to Y$ のイコライザーは $f \circ e = g \circ e$ とのユニバーサル射 $e$ であり、コイコライザーはデュアル (@def:lim-equalizer) です。準同型写像のカーネルはイコライザー (@prop:lim-kernel-equalizer) であり、商セット、商グループ、商空間はコイコライザー (@ex:lim-coequalizers) です。
- プルバック スクエアはファイバー製品 $X \times_Z Y$ をユニバーサルにし、プッシュアウト スクエアは 2 つのオブジェクトを 3 番目のオブジェクト (@def:lim-pullback) に沿って接着します。プルバックは四角貼り付け (@prop:lim-pasting) であり、単型のプルバックは単型 (@prop:lim-mono-pullback) です。ウェッジ和、付加スペース、および結合された自由積はプッシュアウト (@ex:lim-pushouts) です。
- 図は、小カテゴリ (@def:lim-diagram) の関手 $D \colon J \to \mathcal{C}$ です。その上の円錐は $D$ (@def:lim-cone) と可換な射の族であり、極限は終端円錐 (@def:lim-limit) です。制限は、一意の同型写像 (@thm:lim-unique) までは一意です。 $\mathsf{Set}$ では、制限は互換性のあるファミリーのセットであり、コリミットは素結合 (@prop:lim-set) の商です。 $p$ 進数の整数は、リング $\mathbb{Z}/p^n$ の制限です。
- すべての制限は、積 (@thm:lim-products-equalizers) 間の 2 つの射のイコライザーです。したがって、$\mathsf{Set}$、$\mathsf{Grp}$、$\mathsf{Ab}$、$\mathsf{Mod}_R$、$\mathsf{Ring}$、および $\mathsf{Top}$ が完成し、$\mathsf{Top}$ は初期トポロジと最終トポロジ (@thm:lim-top) を採用します。ポセットは、完全なラティス (@prop:lim-complete-lattice) になったときに完全になります。フィールドのカテゴリには、$\mathbb{F}_2$ と $\mathbb{F}_3$ (@prop:lim-fields) の積がありません。
- 関手は、制限を保存、反映、または作成できます (@def:lim-preserves)。ホム関手は制限を保持します (@thm:lim-hom-preserves)。忘却関手 $\mathsf{Grp} \to \mathsf{Set}$ は制限 (@prop:lim-grp-creates) を作成しますが、余積は保持しません。忘却関手 $\mathsf{Top} \to \mathsf{Set}$ は、制限と限界を保持し、どちらも作成しません。関手 カテゴリの制限は各オブジェクト (@thm:lim-pointwise) で計算され、制限は制限と交換されます (@cor:lim-commute)。
- フィルタリングされたカテゴリには、オブジェクトと平行射 (@def:lim-filtered) の上限があります。フィルタリングされたセットのコリミットでは、後の段階で 2 つの要素が等しくなるとき (@prop:lim-filtered-set)、2 つの要素は等しくなります。有理数とプリューファー群はフィルタリングされた限界です。フィルタリングされた集合の限界は有限限界 (@thm:lim-filtered-commute) と可換であり、仮説が必要です。
- パッケージ `finlim` は、有限集合の有限図の極限を互換性のあるファミリとして計算し、union-find によって限界を計算し、指定された頂点のすべての円錐をテストすることによって円錐の普遍的なプロパティをチェックします。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\langle f, g \rangle$ |コンポーネント $f$ および $g$ を含む積への射影 | |
| $[f, g]$ |コンポーネント $f$ および $g$ との余積からの射。 |
| $X \times_Z Y$ | 2 つのマップ $f$ の $X$ から $Z$ と $g$ の $Y$ から $Z$ のファイバー積、プルバック スクエアの頂点 | @sec:lim-pullbacks |
| $B \sqcup_A C$ | 2 つのマップ $f$ の $A$ から $B$ および $g$ の $A$ から $C$ への押し出し、$A$ に沿った $B$ と $C$ の接着 | @sec:lim-pullbacks |
| $\lim D$ |ダイアグラムの極限 $D$ | |
| $\operatorname{colim} D$ |ダイアグラム $D$ の限界 | |
