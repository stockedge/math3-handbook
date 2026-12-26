---
title: 演習
---

::: exercise exr:cenum-evens {level=1}
@thm:cenum-equivalent-forms の 4 つの形式それぞれで偶数のセットを説明します。
:::

::: exercise exr:cenum-squares {level=1}
$x \mapsto x^2$ の範囲が c.e. であることを示します。次に、厳密に増加するすべての計算可能な関数の合計の範囲が決定可能であることを示します。 $K$ のメンバーを昇順に出力するプログラムは存在しないと結論付けます。
:::

::: exercise exr:cenum-injective {level=1}
あらゆる無限の西暦が存在することを示してください。 set は、単射合計の計算可能な関数の範囲です。どのC.E.セットではないですか？
:::

::: exercise exr:cenum-dlo {level=1}
端点のない密な線形次数の理論 $\mathrm{DLO}$ が決定可能であることを示します。 @prop:dfn-dlo-completeを使用してください。
:::

::: exercise exr:cenum-uniform {level=2}
すべての $a$ および $b$ について、$W_{u(a, b)} = W_a \cup W_b$ および $W_{i(a, b)} = W_a \cap W_b$ を使用して 2 つの引数の計算可能な関数 $u$ および $i$ の合計を求めます。
:::

::: exercise exr:cenum-decidable-subset {level=2}
あらゆる無限の西暦が存在することを示してください。 set には無限の決定可能なサブセットがあります。
:::

::: exercise exr:cenum-tot-diagonal {level=2}
@thm:cenum-rice-shapiro なしで、$\mathrm{Tot}$ が c.e. ではないことを示します。 $\mathrm{Tot}$ が計算可能な合計 $h$ の範囲であると仮定し、$x \mapsto \varphi_{h(x)}(x) + 1$ を見てください。
:::

::: exercise exr:cenum-graph {level=2}
部分関数 $f \colon \mathbb{N} \rightharpoonup \mathbb{N}$ は、そのグラフ $\{ (x, y) : f(x) = y \}$ が c.e. である場合にのみ計算可能であることを示します。
:::

::: exercise exr:cenum-cofinite {level=2}
$\{ e : \mathbb{N} \setminus W_e \text{ is finite} \}$ が c.e. のどちらでもないことを示します。共同研究者でもありません。
:::

::: exercise exr:cenum-self-domain {level=2}
$W_e = \{ e \}$ を持つ $e$ と、$P_e$ と $P_{e + 1}$ が同じ関数を計算するような $e$ があることを示します。
:::

::: exercise exr:cenum-finite-codes {level=3}
$\operatorname{code}(\pi(x_1, \theta(x_1)), \dots, \pi(x_k, \theta(x_k)))$ によってドメイン $x_1 < \dots < x_k$ を持つ有限関数 $\theta$ をコーディングします。 $\mathcal{C}$ を c.e とします。クラス。 $\mathcal{C}$ の有限関数のコードの集合が c.e. であることを示します。
:::

::: exercise exr:cenum-converse {level=3}
$\mathcal{C}$ を、$\overline{K}$ のある時点で定義される部分計算可能な $\psi$ のクラスとする。 $\mathcal{C}$ は @thm:cenum-rice-shapiro のプロパティを持っていますが、c.e ではないことを示します。
:::

::: exercise exr:cenum-index-inseparable {level=3}
@thm:cenum-recursion を使用して、$\{ e : \varphi_e(0) = 0 \}$ と $\{ e : \varphi_e(0) = 1 \}$ が帰納的に分離できないことを示します。
:::

::: exercise exr:cenum-simple {level=3}
C.E.と呼ばれるポスト。 $\overline{S}$ が無限で、無限 c.e. が含まれていない場合、$S$ を *単純* に設定します。 [@post1944]を設定します。プログラムがすべての $e$、$x$、$t$ に対応し、各 $e$ に対して、$W_e$ で見つかった最初の $x > 2e$ を $S$ に入れます。 $S$ は単純で決定不可能であることを示します。
:::

::: exercise exr:cenum-kleene1938 {level=4 source=kleene1938}
クLeanは再帰定理を次の形式で述べました。計算可能なすべての部分的な $\psi(z, x)$ に対して、すべての $x$ に対して $\varphi_e(x) \simeq \psi(e, x)$ を伴う $e$ が存在します。 @thm:cenum-recursion からそれを推定し、そこから @thm:cenum-recursion を推定します。
:::

::: exercise exr:cenum-thompson1984 {level=4 source=thompson1984}
トンプソンのコンパイラをモデル化します。 $h$ を全体的で計算可能な正直なコンパイラとし、$L \ne s$ と $L'$ を数値、つまりログイン プログラム、コンパイラのソース、バック ドアを備えたログイン プログラムとします。他のすべての $x$ に対して、$\varphi_e(L) = L'$、$\varphi_e(s) = e$、および $\varphi_e(x) = h(x)$ を含む $e$ があることを示します。クLeanなソース $s$ が与えられた場合に、$e$ がそれ自体を再現する理由を説明してください。
:::

::: exercise exr:cenum-compute {level=2 compute=true}
Go パッケージ `examples/F5/ce` を使用します。

1. `EnumerateK(60)` を実行します。 $K$ のメンバーは何人リストされていますか? $60$ までのどの番号が欠落していますか?
2. `fact` はテストの階乗の変換器であるため、フィボナッチ数の変換器を作成し、その固定小数点を $20$ で実行します。 $1000$単位の燃料で終わりますか？
3. `fmt.Printf` で独自のテキストを出力する Go プログラムを `main` パッケージ内に作成し、`TestQuine` が行うようにその出力とファイルをバイト単位で比較するテストを作成します。
:::

::: exercise exr:cenum-lean {level=2 lean=true}
Lean with Mathlib で、`DecidablePred` インスタンス、`REPred p` および `REPred fun n => ¬p n` を持つ述語 `p : ℕ → Prop` が計算可能であることを証明します。 `ComputablePred.computable_iff_re_compl_re` を使用して、それがこの章のどの定理であるかを言います。
:::

::: lean exr:cenum-lean
:::
