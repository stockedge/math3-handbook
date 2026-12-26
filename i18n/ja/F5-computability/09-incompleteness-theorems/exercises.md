---
title: 演習
---

::: exercise exr:ginc-is-sigma-one {level=1}
これらの式のうち、$\Sigma_1$ はどれですか?また、$\mathfrak{N}$ で $\Sigma_1$ 式と同等のものはどれですか?

1. $\exists z \, (x \cdot z = y)$。
2. $\forall z < y \, \exists u \, (u + z = y)$。
3. $\neg \exists u \, (u \cdot u = x)$。
4. $\forall z \, \exists u \, (z < u \wedge x < u)$。
:::

::: exercise exr:ginc-composite {level=1}
$\mathfrak{N}$ の合成数を定義する有界数式 $\gamma(x)$ を作成します。 $\mathsf{Q} \vdash \gamma(\overline{91})$ と $\mathsf{Q} \vdash \neg \gamma(\overline{13})$ の理由を説明してください。
:::

::: exercise exr:ginc-two-plus-two {level=1}
@def:pa-robinson の公理 Q4 と Q5 から $\bar{2} + \bar{2} = \bar{4}$ を証明し、各行で使用される公理に名前を付けます。
:::

::: exercise exr:ginc-search {level=1}
`Search` はコード $z = 0, 1, 2, \dots$ を試行し、$(x, y)$ と $\pi(x, y) = z$ (@alg:rgm-pair) のペアとして $z$ を読み取ります。 $\exists x \, \exists y \, (x + y = \bar{3} \wedge x \cdot y = \bar{2})$ のどのペアがどのコードで最初に見つかりますか?
:::

::: exercise exr:ginc-factorial {level=2}
階乗のグラフ $y = x!$ に対して $\Sigma_1$ 式を書き、$\beta$ 関数に対して F2 の式 $B(c, d, i, w)$ を使用します。登録プログラムを経由しないでください。
:::

::: exercise exr:ginc-q-theorems-ce {level=2}
$\mathsf{Q}$ の定理が c.e. を形成することを示します。決められないセット。 $\mathsf{Q}$ が反論した一連の文は c.e.ですか?それは決定可能ですか？
:::

::: exercise exr:ginc-pi-one {level=2}
$\mathsf{Q}$ は真の $\Pi_1$ 文 $\forall x \, (\bar{0} + x = x)$ を証明しないことを示します。 2 つの新しい要素 $a$ および $b$ を含むモデル $\mathbb{N}$ を考え、それらに $S$、$+$、および $\cdot$ を手動で定義します。
:::

::: exercise exr:ginc-presburger-fails {level=2}
プレスバーガー算術 $\mathsf{Pr}$ は、$(\mathbb{N}, 0, S, +, <)$ の言語では決定可能です (@thm:pa-presburger-complete)。 @thm:ginc-undecidable の証明が失敗するのはどこですか?どのセットが未定義のままになりますか?
:::

::: exercise exr:ginc-self-inconsistent {level=2}
$T$ を $\mathsf{PA} + \neg \mathrm{Con}_{\mathsf{PA}}$ とします。 $T$ には一貫性があること、$T \vdash \neg \mathrm{Con}_T$ には標準モデルがないことを示します。
:::

::: exercise exr:ginc-lob-cases {level=2}
$T$ は @thm:ginc-lob と同じであり、一貫性があるものとします。 $\bar{0} = \bar{0}$、$\bot$、$\mathrm{Con}_T$ のどの文について、$T$ が $\Box \varphi \to \varphi$ を証明しますか?
:::

::: exercise exr:ginc-graph-sigma-one {level=3}
部分関数 $f \colon \mathbb{N}^k \rightharpoonup \mathbb{N}$ は、グラフが $\Sigma_1$ の場合に正確に計算可能であることを示します。また、グラフが決定可能な場合、合計 $f$ が正確に計算可能であることも示してください。
:::

::: exercise exr:ginc-represented-computable {level=3}
@thm:ginc-representability の逆を証明します。$\mathsf{Q}$ で表現できるすべての合計関数 $f \colon \mathbb{N} \to \mathbb{N}$ は計算可能です。
:::

::: exercise exr:ginc-productive {level=3}
$T \supseteq \mathsf{Q}$ に c.e を持たせます。公理と真の定理、そして $W_i = \{ e : T \vdash \neg \kappa(\bar{e}) \}$ にしましょう。 $\neg \kappa(\bar{i})$ が真であり、$T$ では証明できないことを示します。したがって、@prop:ginc-th-n-not-ce の真の証明不可能な文は、$T$ から計算できます。
:::

::: exercise exr:ginc-lob-from-second {level=3}
第 2 定理からレーブの定理を導き出します。 $T \vdash \Box \varphi \to \varphi$ と $T \nvdash \varphi$ を仮定し、第 2 定理を $T + \neg \varphi$ に適用します。 $\mathsf{PA}$ が $\mathrm{Con}_{T + \neg \varphi} \leftrightarrow \neg \Box \varphi$ を証明することを利用して、演繹定理が正式になります。
:::

::: exercise exr:ginc-godel1931 {level=4 source=godel1931}
ゲーデルは、$\omega$ の一貫性を仮定しました。つまり、$\varphi(x)$ には、すべての $n$ に対して $T \vdash \exists x \, \varphi(x)$ と $T \vdash \neg \varphi(\bar{n})$ が存在しません。 $T \supseteq \mathsf{Q}$ に決定可能な公理があるとし、$T \vdash G \leftrightarrow \neg \Box G$ にします。偽の $\Sigma_1$ 文がない場合の $T \nvdash \neg G$ は、より弱い仮説である $T$ の定理であることを示してください。 @exr:ginc-self-inconsistent の理論は一貫していますが、$\omega$ の理論は一貫していないことを示します。
:::

::: exercise exr:ginc-tennenbaum1959 {level=4 source=tennenbaum1959}
テネンバウムの定理は、順序ではなく、$+$ と $\cdot$ について述べています。 $\mathsf{PA}$ の可算非標準モデルのタイプの計算可能な線形順序を $\mathbb{N}$ 上に構築します: $\mathbb{N}$ の後に $\mathbb{Z}$ の $\mathbb{Q}$ コピーが続きます (@thm:pa-order-type)。
:::

::: exercise exr:ginc-compute {level=2 compute=true}
Go パッケージ `examples/F5/arith` を使用します。

1. $k = 2$ を使用して、`examples/F5/regm` のプログラム `Add`、`Mult`、および `Monus` で `Formula` を実行し、加算、乗算、および切り捨て減算を実行します。 `Count`で原子$B$を数え、`IsSigmaOne`でそれぞれの式が$\Sigma_1$であることを確認します。
2. `Witness` を使用して、入力 $(2, 1)$ 上に証人を構築します。 $t$ と $d$ と $c$ の桁数を報告します。
3. `Check` を使用して、すべての入力について、各式が正しい出力では成立し、間違った出力では失敗することを確認します。
:::

::: exercise exr:ginc-lean-beta {level=2 lean=true}
Lean with Mathlib で、`Nat.beta_unbeta_coe` から `Nat.beta (Nat.unbeta [2, 7, 1]) 1 = 7` を証明します。 `Nat.unbeta` は @alg:ginc-witness のどのステップを実行しますか?
:::

::: lean exr:ginc-lean-beta
:::
