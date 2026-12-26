---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:cenum-sets
1. はい。それは決定可能です。$e$ をデコードし、エントリ $0$ を探します。
2. $P_{\pi_1(z)}$ が $\pi_2(z)$ ステップ内の $\pi_1(z)$ で停止する場合は $f(z) = \pi_1(z)$、それ以外の場合は $f(z) = 0$。空のプログラム $P_0$ はすぐに停止するので、$0 \in K$ になります。
3. $f$ は合計である必要があるため、証人とのペアではない $z$ でも $A$ の値が必要です。
:::

::: answer chk:cenum-complement
1. はい。それは決定可能であり、決定可能なセットは次のとおりです。
2. 停止した $x$ での実行が $t$ ステップかかる場合、アルゴリズムは $t + 1$ ステージの後、$t$ ステージで戻ります。
3. いいえ、$\overline{K}$ (@prop:cenum-k-ce) です。
:::

::: answer chk:cenum-theories
1. @thm:rice-church の言語には対応していません。文は決定可能なセットを形成するため、@thm:cenum-complement によって妥当性が決定可能になります。
2. リストには単語が追加されるだけです。ルール 3 と 4 は単語を短縮するため、長い導出でも $\mathrm{MU}$ に達する可能性があり、有限段階でそれを排除することはできません。
3. $\sigma$ および $\neg \sigma$ 用。
:::

::: answer chk:cenum-rice-shapiro
1. $\{ (5, 0) \}$ など、ドメインに $5$ が含まれる有限関数。
2. 定数 $0$ は合計であり、その下に定数 $0$ となる有限関数はありません。
3. いいえ。その補数 $\{ e : W_e \text{ is infinite} \}$ には ID が含まれており、その有限部分は有限ドメインを持ちます。
:::

::: answer chk:cenum-recursion
1. $\varphi_{\operatorname{pad}(e)} = \varphi_e$ 以降、すべての $e$。
2. すべての入力に対して独自の番号 $e$ を出力します。
3. この定理は数値ではなく関数を比較します。 $f(e) = e + 1$ には固定番号はありません。
:::

::: answer chk:cenum-quines
1. コマンドにはテキストが含まれるため、テキストはそれ自体よりも長くなります。
2. 入力を無視し、$z$ を出力します。
3. テンプレート $s$ は $P_v$ を再生し、$s$ に独自の引用を供給する `Sprintf(s, s)` は $d$ を再生します。
:::

::: answer chk:cenum-inseparable
1. 両方ともはい: $\varphi_e(e)$ には 1 つの値があり、セットは c.e. $A$のように。
2. 偶数。
3. @sec:rice-programs の $g$ では、$\varphi_{g(e)}$ は、$e \in K$ の場合は定数 $0$ となり、それ以外の場合は空になります。つまり$g(e) \in A \cup B \iff e \in K$。
:::

## 演習

::: solution exr:cenum-evens
1. HaltsIfEven のドメイン。 2 と 3。合計の $x \mapsto 2x$ の範囲。 4.$\{ x : \exists y \, x = 2y \}$。
:::

::: solution exr:cenum-squares
$x \mapsto x^2$ は合計で計算可能であるため、形式 3 が適用されます。 $f$ が厳密に増加している場合は、帰納法により $f(n) \ge n$ になります。したがって、プログラムが計算する $x$ が $f(0), \dots, f(x)$ の 1 つである場合、$x$ は正確に範囲内になります。 $K$ を昇順に並べたリストは、$f$ になります。これは、$K$ が無限であり、$K$ が決定可能であるためです。
:::

::: solution exr:cenum-injective
$A$ を計算可能な合計 $f$ の範囲とします。 $f(m)$ が $h(0), \dots, h(n - 1)$ に含まれないように、少なくとも $m$ を $h(n) = f(m)$ とします。 $A$ が無限であるため、そのような $m$ が存在します。したがって、$h$ は合計、単射的、そして $A$ 上になります。有限の c.e. $\mathbb{N}$ の単射関数の範囲は無限であるため、セットはこの形式ではありません。
:::

::: solution exr:cenum-dlo
$\mathrm{DLO}$ は有限言語 $\{ < \}$ に 6 つの公理を持ち、@prop:dfn-dlo-complete によって完成します。 @prop:cenum-complete-decidableが適用されます。
:::

::: solution exr:cenum-uniform
$(a, b, x)$ 上の $P_c$ が $x$ 上の $P_a$ と $P_b$ を 1 ステップずつ順番に実行し、どちらかが停止したら停止します。 $u(a, b) = s^2_1(c, a, b)$にしましょう。 $i$ の場合、プログラムで $x$ で $P_a$ を実行し、次に $x$ で $P_b$ を実行します。
:::

::: solution exr:cenum-decidable-subset
$A$ を計算可能な合計 $f$ の範囲とします。 $g(0) = f(0)$ とし、最低でも $m$ と $f(m) > g(n)$ を $g(n + 1) = f(m)$ とします。 $A$ は無限であるため、$m$ が存在し、$g$ は合計で計算可能であり、厳密に増加します。その範囲は $A$ の無限のサブセットであり、@exr:cenum-squares によって決定できます。
:::

::: solution exr:cenum-tot-diagonal
$\mathrm{Tot} \ne \emptyset$、つまり c.e であればそれは計算可能な合計 $h$ の範囲です。各 $\varphi_{h(x)}$ は合計であるため、$g(x) = \Phi(h(x), x) + 1$ は合計であり、計算可能です。 $g$ のインデックスは $\mathrm{Tot}$ にあるため、一部の $x_0$ では $h(x_0)$ と等しくなります。続いて$g(x_0) = \varphi_{h(x_0)}(x_0) + 1 = g(x_0) + 1$。
:::

::: solution exr:cenum-graph
$f = \varphi_e$ の場合、そのグラフは @exr:murec-graph による $\{ (x, y) : \exists s \, [T(e, x, s) \wedge U(s) = y] \}$ であり、これは形式 4 です。逆に、グラフは $Q$ が決定可能である $\{ (x, y) : \exists s \, Q(x, y, s) \}$ とします。 $x$ で、$z = 0, 1, \dots$ から $Q(x, \pi_1(z), \pi_2(z))$ を検索し、$\pi_1(z)$ を出力します。グラフには $x$ ごとに 1 つの $y$ があるため、検索は $f(x)$ が定義されたときに正確に終了し、次に $f(x)$ で終了します。
:::

::: solution exr:cenum-cofinite
同一性はクラス内にあり、有限領域には無限の補数があるため、有限関数は存在しません。 @thm:cenum-rice-shapiro までに、インデックス セットは c.e ではありません。その補クラスには空の関数が含まれていますが、アイデンティティは含まれていないため、c.e. ではありません。どちらか。
:::

::: solution exr:cenum-self-domain
$x = z$ の場合は $(z, x)$ の $P_b$ を停止し、それ以外の場合はループし、$f(z) = s^1_1(b, z)$ にします。次に、$W_{f(z)} = \{ z \}$、$f$ の固定小数点 $e$ は $W_e = \{ e \}$ になります。 $f(x) = x + 1$ の固定小数点は 2 番目の $e$ を与えます。
:::

::: solution exr:cenum-finite-codes
$(u, x)$ 上の $P_b$ が $u$ をデコードし、$x$ がドメイン内にある場合は $\theta_u(x)$ を出力し、それ以外の場合はループし、$t(u) = s^1_1(b, u)$ を実行します。要求されたセットは $\{ u : u \text{ codes a finite function} \} \cap t^{-1}(A)$ で、$A$ は $\mathcal{C}$ のインデックス セットです。最初のセットは決定可能で、2 番目のセットは c.e. です。 by @prop:cenum-union。
:::

::: solution exr:cenum-converse
一部の $x \in \overline{K}$ に対して $\psi(x)$ が定義されている場合、$\psi$ から $\{ x \}$ までの制限は、$\mathcal{C}$ の有限部分になります。逆に、$\mathcal{C}$ のメンバーより上の関数は $\mathcal{C}$ にあります。ここで、s-m-n 定理により、$t(x)$ を $x$ でのみ定義された関数のインデックスとします。次に、$x \in \overline{K} \iff t(x) \in \{ e : \varphi_e \in \mathcal{C} \}$ なので、このセットは c.e ではありません。
:::

::: solution exr:cenum-index-inseparable
$C$ を決定可能にして分離し、$z_0$ と $z_1$ を定数 $0$ と $1$ のインデックスとします。 $x \in C$ の場合は $f(x) = z_1$、それ以外の場合は $f(x) = z_0$ とし、固定小数点 $e$ を使用します。 $e \in C$ の場合、$\varphi_e(0) = 1$ となるため、$e$ が 2 番目のセットに入り、$C$ が回避されます。 $e \notin C$ の場合は、$\varphi_e(0) = 0$ となるため、$e$ は $C$ の内側にある最初のセットに含まれます。
:::

::: solution exr:cenum-simple
プログラムでは $S$ がリストされているため、$S$ は c.e. です。各 $e$ は、$2e$ より大きい数値を最大 1 つ追加します。したがって、$S$ の最大 $n$ メンバーは $2n + 1$ を下回り、$\overline{S}$ にはこれらの番号のうち少なくとも $n + 1$ が含まれます。 $W_e$ が無限の場合、$2e$ より上のメンバーがあるため、$S$ は $W_e$ および $W_e \not\subseteq \overline{S}$ と一致します。 $S$ が決定可能であれば、$\overline{S}$ は無限大の c.e. になります。 $\overline{S}$内にセットします。
:::

::: solution exr:cenum-kleene1938
$\psi$ が与えられた場合、$(z, x)$ 上の $P_b$ で $\psi(z, x)$ と $f(z) = s^1_1(b, z)$ を計算させます。 $f$ の固定小数点 $e$ には $\varphi_e(x) \simeq \varphi_{f(e)}(x) \simeq \psi(e, x)$ があります。逆に、$f$ が与えられた場合、Kleene の形式を $\psi(z, x) \simeq \Phi(f(z), x)$ に適用します。
:::

::: solution exr:cenum-thompson1984
$x = L$ の場合は $\psi(z, x)$ を $L'$、$x = s$ の場合は $z$、それ以外の場合は $h(x)$ とします。これは計算可能であるため、@exr:cenum-kleene1938 は $\varphi_e(x) = \psi(e, x)$ で $e$ になります。 $e$ によってコンパイルされると、クLean ソース $s$ は $e$ 自体になり、再び $L$ が $L'$ になります。バックドアのソースはもう必要ありません。
:::

::: solution exr:cenum-compute
1. $56$メンバー。欠落している番号は、$22$、$30$、$39$、$49$、および $60$ で、そのプログラムはループ $\mathrm{dec}(0, 1)$ で始まります。
2. テスト `TestComputeExercise` がチェックすると、$6765$ が返されます。 $1000$ 単位の燃料では、固定小数点が小さい値を何度も再計算するため、失敗します。
3. 1 つの答えは、テンプレートを最上位に維持し、どの行にもタブが必要ないようにします。

```text
package main

import "fmt"

var s = "package main\n\nimport \"fmt\"\n\nvar s = %q\n\nfunc main() { fmt.Printf(s, s) }\n"

func main() { fmt.Printf(s, s) }
```

`go run main.go` の出力はバイトごとのファイルであり、`gofmt` はそれをそのまま残します。テストではプログラムを実行し、その出力を `os.ReadFile("main.go")` と比較できます。
:::

::: solution exr:cenum-lean
```lean
theorem ce_and_co_ce {p : ℕ → Prop} [DecidablePred p] (h1 : REPred p)
    (h2 : REPred fun n => ¬p n) : ComputablePred p :=
  ComputablePred.computable_iff_re_compl_re.2 ⟨h1, h2⟩
```

これは@thm:cenum-complementの一方向です。
:::
