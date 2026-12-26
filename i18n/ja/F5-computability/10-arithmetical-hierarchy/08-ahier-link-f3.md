---
title: 「リンク: 序数に沿ってジャンプします」
---

ジャンプ $\emptyset, \emptyset', \emptyset'', \dots$ は、F3 の順序数に沿って有限レベルを超えて進みます。このボリュームの後の章は、このセクションに依存しません。

## 算術集合を超えて {#sec:ahier-link-ordinals link=F3}

有限ジャンプを 1 つのセットにまとめて、
$$ \emptyset^{(\omega)} = \{ \pi(n, x) : x \in \emptyset^{(n)} \} . $$
$x \mapsto \pi(n, x)$ は $\emptyset^{(n)}$ をそれに縮約するため、$\emptyset^{(\omega)}$ は算術的ではありません (@thm:ahier-proper、@thm:ahier-closure)。そのジャンプは $\emptyset^{(\omega + 1)}$ で、順序数 (@def:wo-ordinal) によってインデックスが付けられます。次に進むには、プログラムにはより大きな順序数の名前が必要です。

計算可能な適切な順序は、決定可能なフィールドと関係を持つ適切な順序 (@def:wo-well-order) です。 $\mathbb{N} \times \mathbb{N}$ の辞書編集順序は、順序タイプ (@def:wo-order-type) $\omega^2$ の @prop:wo-lex-product による適切な順序です。つまり、$(0, b)$ のペアが $\omega$ のコピーを形成し、次に $(1, b)$ のペアが形成されます。ペアリング関数 (@alg:rgm-pair) を介して計算可能 (@fig:ahier-ordinals)。

::: figure fig:ahier-ordinals {fig=f5-ahier-ordinals width=1.0}
$\mathbb{N} \times \mathbb{N}$ の辞書順。各列は $\omega$ のコピーであり、列は相互に続くため、タイプは $\omega^2$ になります。各ポイントにはコード $\pi(a, b)$ が付けられます。
:::

計算可能な順序に沿って、上記のような合計を限界値としてジャンプを繰り返します。クLeanの $\mathcal{O}$ は、そのような次数の順序数を [@kleene1938] と名付け、再帰定理 (@thm:cenum-recursion) は名前に沿ったジャンプを定義します。このような反復ジャンプで計算可能なセットは、超算術セットです。クLeanは、それらが分析階層の $\Delta^1_1$ セットであり、その量化子もセット [@kleene1955] に及ぶことを証明しました。 F13 は、計算可能な順序数によって理論を測定します。

::: check chk:ahier-link-ordinals
1. $\emptyset^{(\omega)}$ は、一部の $n$ の $\emptyset^{(n)}$ で計算可能ですか?
2. すべてのペア $(0, b)$ のうち、@fig:ahier-ordinals の順で要素が最も小さいペアはどれですか?
3. $\mathbb{N}$ 上で $\omega + 1$ 型の計算可能な適切な順序を与えます。
:::
