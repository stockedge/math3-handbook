---
title: 演習
---

::: exercise exr:murec-total {level=1}
$x \mapsto \mu y \, [\, x + y = 3 \,]$は合計ですか?そのドメインとその値を指定し、@fig:murec-search の 2 つのケースのどちらが未定義の場合に未定義にするかを言います。
:::

::: exercise exr:murec-sqrt-ten {level=1}
$x = 10$ で $\mu y \, [\, y^2 \ge x \,]$ を計算し、検索で試行される各 $y$ のテストの値を書き込みます。結果を $10$ の整数平方根と比較し、どちらの $x$ について 2 つの関数が一致するかを判断します。
:::

::: exercise exr:murec-half {level=1}
@prop:murec-inverse による最小化として、$x \mapsto 2x$ の逆数を書き込みます。そのドメインを指定し、@prop:murec-inverse のパート 2 を使用して、$13$ と $14$ が範囲内にあるかどうかを判断します。
:::

::: exercise exr:murec-isqrt {level=2}
$r(x) = \lfloor \sqrt{x} \rfloor$ にしましょう。

1. $r(x) = \mu y \, [\, (y + 1)^2 > x \,]$ を示し、検索が $y \le x$ で停止することを示します。
2. $r$ は @def:prec-bounded-minimization を使用して基本帰納的であると結論付けます。
3. @fig:murec-search のように、$r$ を 1 つの $\operatorname{Mu}$ を持つ項として記述し、予算評価ツールを使用するか手動で $x = 10$ で評価します。
:::

::: exercise exr:murec-finite-domain {level=2}
1. $f(x) = \mu y \, [\, \operatorname{sg}(x \mathbin{\dot -} 2) + y = 0 \,]$ がドメイン $\{0, 1, 2\}$ に対して部分帰納的であることを示します。
2. 有限領域を持つすべての部分関数が部分帰納的であることを示します。
:::

::: exercise exr:murec-composition-domain {level=2}
$h(x) = \mu y \, [\, 2y = x \,]$ と $q(x) = \mu y \, [\, y^2 = x \,]$ とします。 @prop:murec-composition-partial を使用して、$h \circ q$、$q \circ h$、および $\operatorname{zero} \circ h$ のドメインを検索します。 $\operatorname{zero} \circ h$ は関数 $\operatorname{zero}$ ですか?
:::

::: exercise exr:murec-config-code {level=2}
第 1 章のプログラム Add の実行を入力 $0, 1$ に構成 $(\ell; r_0, r_1, r_2, r_3)$ として書き込みます。最初の構成と停止中の構成のコード @eq:murec-config-code と、実行のコードの $U$ を計算します。この実行は @fig:murec-t-predicate の実行とどの構成コードを共有しますか?
:::

::: exercise exr:murec-goldbach {level=2}
1. @eq:murec-goldbach の括弧内に述語を記述し、量化子を $2n$ で区切って、それが基本帰納的であると結論付けます。
2. $G(n)$ を @eq:murec-goldbach および $\gamma'(x) = \mu n \, [\, n \ge x \wedge G(n) \,]$ のかっこ内の述語とします。 $\gamma'$ が部分帰納的であること、Goldbach の予想が $\gamma'$ が空の領域を持つ場合に正確に成り立つこと、および予想に有限数の反例がある場合に $\gamma'$ の領域が正確に有限であることを示します。
3. これにより、プログラムが推測が成り立つかどうかを判断できない理由を説明してください。
:::

::: exercise exr:murec-integers {level=2}
@sec:murec-equivalence のコード $\zeta$ の場合:

1. コード $-2$、$3$、$-6$ を計算し、整数とコード $3$ および $6$ の積がコード $11$ になることを確認します。
2. 整数の乗算を場合分けの定義としてコードに記述し、それが原始的な帰納的であることを示します。
:::

::: exercise exr:murec-rule110 {level=2}
$n$ セルの行 $w_1 \cdots w_n \in \{0, 1\}^n$ を $\operatorname{code}(w_1, \dots, w_n)$ でコーディングします。

1. 行のコードからルール 110 の 1 ステップ後の行のコードへのマップ (両端を $0$ とする) が原始帰納的であることを示します。
2. $(z, t) \mapsto$ $t$ ステップ後の行のコードがプリミティブ帰納的であることを示します。
3. この演習では @thm:murec-step-primitive のどの部分をコピーしますか?
:::

::: exercise exr:murec-compile-registers {level=3}
1. $\operatorname{Mu}(f)$ 用の @alg:murec-compile のマクロ プログラムは $R_1, \dots, R_k$ を変更せず、$\operatorname{Rec}(f, g)$ 用のマクロ プログラムは $R_0$ と $R_k, R_{k + 1}, R_{k + 2}$ のみを変更することを示します。
2. $\operatorname{proj}^3_2$ のプログラム $\mathrm{copy}(2, 0)$、$\mathrm{halt}$ は、$R_0$ および $R_2$ と名前を付けます。 $R_2$ 以降の新しいレジスタのみを使用して @alg:rgm-expand で拡張し、$5, 7, 9$ で実行して、何が問題になるかを確認します。次に、$R_3$ の後の新しいレジスタを使用して拡張します。
:::

::: exercise exr:murec-step-clear {level=3}
命令 $\mathrm{zero}(r)$ をレジスタ マシンに追加します。命令 $\mathrm{zero}(r)$ は、$R_r$ を $0$ に設定し、番号 $3r + 2$ で次の命令に進みます。一方で、$\mathrm{inc}(r)$ と $\mathrm{dec}(r, j)$ は $3r + 1$ と $3\pi(r, j) + 3$ を取得します。このマシンの @thm:murec-step-primitive の形式を証明し、正規形式定理が成立すると結論付けます。
:::

::: exercise exr:murec-graph {level=3}
$T = T_1$ および $U$ または @def:murec-t-predicate を使用して、次を表示します。

1. $\varphi_e(x)$ は、$\exists s \, T(e, x, s)$ のときに正確に定義されます。
2. まさに$\exists s \, [\, T(e, x, s) \wedge U(s) = y \,]$のときの$\varphi_e(x) = y$。

したがって、計算可能な関数の領域とグラフは、原始的な再帰関係の投影です。第 8 章では、このクラスのセットに名前を付けます。
:::

::: exercise exr:murec-pair-search {level=3}
@prop:murec-one-mu では、関数 $u$ がペアの前半である $\pi_1$ であると解釈できることを示します。$k$ 引数のすべての部分再帰 $f$ は、プリミティブ再帰 $g$ の $f(x) \simeq \pi_1(\mu z \, [\, g(x, z) = 0 \,])$ になります。 (値と実行のペアを検索します。)
:::

::: exercise exr:murec-kleene1936 {level=4 source=kleene1936}
一般的な再帰関数に関する Kleene の論文 [@kleene1936] を読んでください。

1. 正規形定理はどのような形式で記述されていますか?また、その述語は、レジスタ プログラムのコード実行である @def:murec-t-predicate の $T_k$ とどのように異なりますか?
2. Kleene は、プログラムではなく、方程式系で定義された一般的な再帰関数を操作します。彼の証明において、プログラムの実行の役割を果たすものは何でしょうか?
:::

::: exercise exr:murec-gandy1980 {level=4 source=gandy1980}
Gandy のメカニズム [@gandy1980] の原則に関する論文を読んでください。

1. 彼の 4 つの原則を自分の言葉で述べ、@fig:murec-gandy のような有限行のセル オートマトンがそれらを満たしているかどうかを確認してください。
2. すべての部品が 1 ステップ内で、任意の距離で、数に制限なく相互に作用する機械を考えてみましょう。それはどの原則に違反しているのでしょうか?また、ガンディの定理は計算内容について何も述べていないのはなぜですか?
:::

::: exercise exr:murec-compute {level=2 compute=true}
Go パッケージ `examples/F5/mu` を `examples` の `go test ./F5/mu` とともに使用するか、独自のプログラムを使用します。

1. パッケージの用語 $\operatorname{mult}$、$\dot -$、および $\lfloor \sqrt{\cdot} \rfloor$ をレジスタ プログラムにコンパイルし、@sec:murec-to-machines のテーブルの引数に対して実行し、テーブルの値、命令、およびステップを確認します。
2. 同じ項を`Eval`で評価し、呼び出し数を確認します。コンパイルされたプログラムのステップ数は、呼び出し回数のほぼ定数倍ですか?
3. `Eval` が $\lfloor \sqrt{20} \rfloor$ を返す最小の予算を見つけます。
:::

::: exercise exr:murec-lean {level=2 lean=true}
Lean with Mathlib で、`Primrec.nat_mul`、`Primrec.succ`、`Primrec.id`、`Primrec.comp`、`Primrec₂.comp`、`Primrec.to_comp` から `Computable (fun n : ℕ => n * n + 1)` を証明します。次に、`Nat.rfind_spec`、`Nat.rfind_min`、および `Nat.Partrec.Code.exists_code` の記述を読み、この章のどの結果が一致するかを言います。
:::

::: lean exr:murec-lean
:::
