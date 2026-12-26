---
title: ペアノ算術が証明するもの
---

帰納図式では、F1 が帰納法で証明した算術法則が $\mathsf{PA}$ の定理になります。 $\mathsf{PA}$ の任意のモデル $\mathfrak{M}$ でそれらを証明し、@sec:pa-axioms と同様に完全性を使用します。 $\mathrm{I}_\varphi$ を適用するには、パラメータの固定値について $\varphi(0)$ と $\varphi(x)$ から $\varphi(S(x))$ へのステップをチェックします。 $\mathsf{PA}$ が普遍閉包を導出するとき、式 $\varphi$ に対して $\mathsf{PA} \vdash \varphi$ と書きます。

## 足し算と掛け算の法則

::: proposition prop:pa-add-commutative (PA の算術の法則)
$\mathsf{PA}$ は次の式を証明します。

1. $0 + x = x$ および $S(x) + y = S(x + y)$;
2. $x + y = y + x$ および $(x + y) + z = x + (y + z)$;
3. $x + z = y + z \to x = y$;
4. $x \cdot y = y \cdot x$、$(x \cdot y) \cdot z = x \cdot (y \cdot z)$、$x \cdot (y + z) = x \cdot y + x \cdot z$。
:::

::: proof
パート 1 と 2 を証明します。@exr:pa-arith-laws はパート 3 と 4 を要求します。

1. $\varphi(x)$ を $0 + x = x$ とします。すると Q4 で $\varphi(0)$ が成立し、$0 + x = x$ の場合は Q5 で $0 + S(x) = S(0 + x) = S(x)$ が成立します。したがって、$\mathrm{I}_\varphi$ は $\forall x \, \varphi(x)$ になります。 2 番目の法則では、$x$ を修正し、パラメータ $x$ を使用して $y$ に帰納法を使用します。 Q4までの$y = 0$、$S(x) + 0 = S(x) = S(x + 0)$用。 $S(x) + y = S(x + y)$ の場合、Q5 を 2 回実行することで $S(x) + S(y) = S(S(x) + y) = S(S(x + y)) = S(x + S(y))$ になります。
2. $x$ を修正し、$y$ で誘導を使用します。 $y = 0$、$x + 0 = x = 0 + x$の場合はQ4とパート1。$x + y = y + x$の場合は、$x + S(y) = S(x + y) = S(y + x) = S(y) + x$はQ5とパート1。結合性の場合、$x$と$y$を修正し、$z$で帰納法を使用します。 $z = 0$ の場合、両側は $x + y$ に等しくなります。ステップは $(x + y) + S(z) = S((x + y) + z) = S(x + (y + z)) = x + S(y + z) = x + (y + S(z))$、Q5 が 3 回です。
:::

可換性の証明では、パラメータ $x$ を使用した式 $x + y = y + x$ の帰納法を使用します。 @prop:pa-q-not-commutative のモデルは $\mathsf{Q}$ を満たしますが、この帰納公理は満たしません。

## 注文

::: proposition prop:pa-order (ペンシルバニア州の秩序法)
$\mathsf{PA}$ は次の式を証明します。

1. $\neg (x < x)$、および$(x < y \wedge y < z) \to x < z$。
2. $x < y \vee x = y \vee y < x$;
3. $x < S(y) \leftrightarrow x \leq y$;
4. $0 \leq x$;
5. $x < y \to x + z < y + z$、および$(x < y \wedge z \neq 0) \to x \cdot z < y \cdot z$。
:::

::: proof
パート 3 は、$\mathsf{Q}$ から @prop:pa-numerals で証明されました。パート 4 は、$0 + S(y) = S(y)$ by @prop:pa-add-commutative 以来、Q3 に続きます。

パート 1: Q8 までに、$x < x$ は、一部の $z$ では $x + S(z) = x$ を意味します。 $x$ では $\forall z \, (x + S(z) \neq x)$ を帰納法で示します。 $x = 0$、$0 + S(z) = S(z) \neq 0$の場合はQ1まで。 $S(x) + S(z) = S(x)$ の場合、@prop:pa-add-commutative のパート 1 で $S(x + S(z)) = S(x)$、つまり Q2 で $x + S(z) = x$ になります。推移性の場合、$x + S(u) = y$ と $y + S(v) = z$ の場合は $z = x + (S(u) + S(v)) = x + S(S(u) + v)$、つまり $x < z$ になります。

パート 2 では、式 $\forall y \, (x < y \vee x = y \vee y < x)$ に対して $x$ の帰納法を使用します。 $x = 0$ の場合、パート 4 では $0 = y$ または $0 < y$ が与えられます。 $x$ のクレームを仮定し、$y$ が与えられるとします。 $y \leq x$ の場合、パート 3 により $y < S(x)$。$x < y$ の場合、一部の $z$ については $x + S(z) = y$。 $z = 0$の場合は$y = S(x)$。 $z = S(w)$なら$y = S(x + S(w)) = S(x) + S(w)$、つまり$S(x) < y$。

パート5は@exr:pa-arith-lawsです。
:::

したがって、$\mathsf{PA}$ の各モデルでは、関係 $<$ は最小要素 $0$ を持つ線形次数になります。パート 3 では、厳密に $x$ と $S(x)$ の間に位置する要素はないため、順序は *離散* になります。

## 最小数の原則

F1 の整序原理では、空ではない自然数の各セットには最小の要素があるとされています。 $\mathsf{PA}$ では、これは式ごとに 1 つの文となるスキーマになります。

::: proposition prop:pa-least-number (最小数の原則)
$\mathcal{L}_A$ の各式 $\varphi(x, \bar{y})$ について、
$$ \mathsf{PA} \vdash \exists x \, \varphi(x, \bar{y}) \to \exists x \, \bigl( \varphi(x, \bar{y}) \wedge \forall z \, (z < x \to \neg \varphi(z, \bar{y})) \bigr) . $$
:::

::: proof
$\mathsf{PA}$ のモデル $\mathfrak{M}$ の $\bar{y}$ の値を固定し、$x$ の要素が $\varphi$ を持つ最小の要素ではないと仮定します。 $\psi(x)$ を $\forall z \, (z < x \to \neg \varphi(z))$ とし、パラメータ $\bar{y}$ を指定します。すると、@prop:pa-numerals のパート 3 によって $\psi(0)$ が成り立ちます。 $\psi(x)$ と仮定します。 $z < S(x)$ の場合は、@prop:pa-order のパート 3 による $z < x$ または $z = x$。最初のケースでは、$\neg \varphi(z)$ by $\psi(x)$。 2 番目のケースでは、$\varphi(x)$ は $x$ を $\varphi$ の最小要素にするため、$\neg \varphi(x)$ になります。したがって、$\psi(S(x))$ が成り立ち、$\mathrm{I}_\psi$ は $\forall x \, \psi(x)$ となります。これで、各 $x$ は $x < S(x)$ および $\psi(S(x))$ を満たすため、$\neg \varphi(x)$ になります。したがって、$\neg \exists x \, \varphi(x)$。
:::

## 余りのある除算

::: proposition prop:pa-division (PAでの残りによる除算)
$\mathsf{PA} \vdash y \neq 0 \to \exists q \, \exists r \, (r < y \wedge x = y \cdot q + r)$、および $q, r$ のペアは一意です。特に、$\mathsf{PA}$ は、各 $x$ が偶数または奇数であり、両方ではないことを証明します。
$$ \mathsf{PA} \vdash \exists q \, (x = q + q \vee x = S(q + q)) . $$
:::

::: proof
$y \neq 0$ を修正し、$x$ で誘導を使用します。 $x = 0$ の場合は、$q = 0$ と $r = 0$ を取得し、次に @prop:pa-order のパート 4 による $0 < y$、および $y \cdot 0 + 0 = 0$ を取得します。 $x = y \cdot q + r$ と $r < y$ を仮定します。続いてQ5までに$S(x) = y \cdot q + S(r)$。 $r < y$ から $S(r) \leq y$ が得られます。それ以外の場合は、@prop:pa-order のパート 2 による $y < S(r)$、つまり、$r < y$ とパート 1 に対するパート 3 による $y \leq r$ です。$S(r) < y$ の場合、ペア $q, S(r)$ が機能します。 $S(r) = y$ の場合、Q7 と Q4 による $S(x) = y \cdot q + y = y \cdot S(q) + 0$、および $S(q), 0$ のペアが機能します。

一意性を高めるために、$y \cdot q + r = y \cdot q' + r'$ を $r, r' < y$ とし、$q < q'$ を想定し、一部の $k$ については $q' = q + S(k)$ とします。次に$y \cdot q' + r' = y \cdot q + y \cdot S(k) + r'$、$y \cdot S(k) \geq y > r$。 @prop:pa-order のパート 5 では、$y \cdot q' + r' > y \cdot q + r$ という矛盾が生じます。つまり、$q = q'$、そして @prop:pa-add-commutative のパート 3 による $r = r'$ です。最後のクレームは、$\bar{2} \cdot q = q + q$ 以降の $y = \bar{2}$ のケースです。
:::

## 有界量化子

一部の式は有限探索で確認できます。 $x$ が $t$ という用語に現れない場合は、次のように書きます。
$$ \forall x < t \; \varphi \quad \text{for} \quad \forall x \, (x < t \to \varphi), \qquad \exists x < t \; \varphi \quad \text{for} \quad \exists x \, (x < t \wedge \varphi) . $$
これらは *有界量化子* です。

::: definition def:pa-delta-zero (有界式)
$\mathcal{L}_A$ の **有界式**、または $\Delta_0$ 式は、原子式を含む式の最小セットを形成し、接続詞および有界量化子 $\forall x < t$ および $\exists x < t$ の下で閉じられます。
:::

::: lean def:pa-delta-zero
:::

式 $\exists z < S(y) \; (x \cdot z = y)$ は、$x$ が $y$ を割ることを示しています。式
$$ \bar{1} < x \wedge \forall y < x \; \forall z < x \; \neg (y \cdot z = x) $$
$x$ が素数であると言います。式 $\exists y \, (y + y = x)$ は有界ではありませんが、$\mathfrak{N}$ では有界の式 $\exists y < S(x) \; (y + y = x)$ と同等です。

::: proposition prop:pa-delta-zero-absolute (有界式はQで決まる)
$\varphi(x_1, \dots, x_k)$ を有界式とし、$n_1, \dots, n_k \in \mathbb{N}$ とします。 $\mathfrak{N} \models \varphi[n_1, \dots, n_k]$の場合は$\mathsf{Q} \vdash \varphi(\bar{n}_1, \dots, \bar{n}_k)$。それ以外の場合は、$\mathsf{Q} \vdash \neg \varphi(\bar{n}_1, \dots, \bar{n}_k)$。
:::

::: proof
$\mathfrak{M} \models \mathsf{Q}$ にしましょう。 $\varphi$ の帰納法により、$\mathfrak{N} \models \varphi[n_1, \dots, n_k]$ の場合に限り、$\mathfrak{M} \models \varphi(\bar{n}_1, \dots, \bar{n}_k)$ となることを示します。そうすれば、完全性が主張を与えます。 $t$ を $x_1, \dots, x_k$ 内の変数を持つ項とし、$m$ を $\mathfrak{N}$ における $n_1, \dots, n_k$ の値とします。 @prop:pa-numerals のパート 1 と $t$、$\mathsf{Q} \vdash t(\bar{n}_1, \dots, \bar{n}_k) = \bar{m}$ の誘導による。したがって、原子式 $t = u$ または $t < u$ は、$\mathfrak{M}$ の 2 つの数値を比較し、@prop:pa-numerals のパート 2 とパート 4 は、$\mathfrak{M}$ が $\mathfrak{N}$ と同じ答えを与えることを示しています。接続詞の手順は直接的です。

上記のように、$\varphi$ を $\forall x < t \; \psi$ とし、$m$ を $t$ の値とします。 @prop:pa-numerals のパート 3 により、$\bar{m}$ より下の $\mathfrak{M}$ の要素は、まさに $\bar{0}, \dots, \overline{m - 1}$ の値になります。したがって、各 $j < m$ が $\mathfrak{M} \models \psi(\bar{j}, \bar{n}_1, \dots, \bar{n}_k)$ の場合に限り、$\mathfrak{M} \models \varphi(\bar{n}_1, \dots, \bar{n}_k)$ になります。帰納法仮説によれば、これは、各 $j < m$ が $\mathfrak{N} \models \psi[j, n_1, \dots, n_k]$ である場合にのみ、つまり $\mathfrak{N} \models \varphi[n_1, \dots, n_k]$ である場合にのみ成立します。 $\exists x < t \; \psi$の場合は「一部の$j < m$」と同じです。
:::

$\varphi$ が制限された式 $\exists x \, \varphi$ は、$\Sigma_1$ 式と呼ばれます。 $\Sigma_1$ 文 $\exists x \, \varphi(x)$ が $\mathfrak{N}$ で true の場合、一部の $n$ では $\mathfrak{N} \models \varphi[n]$ になります。つまり、@prop:pa-delta-zero-absoluteによる$\mathsf{Q} \vdash \varphi(\bar{n})$、および$\mathsf{Q} \vdash \exists x \, \varphi(x)$です。真の $\Sigma_1$ 文はそれぞれ、$\mathsf{Q}$ の定理です。第 11 章ではこの事実を利用しています。

証明によりアルゴリズムが得られます。それぞれの有界量化子の範囲は有限多数の数値にわたるため、その真理値はそれらを試行することで見つかります。

::: algorithm alg:pa-delta-zero (有界公式の真実)
入力: 有界数式 $\varphi$ とその自由変数の数値。出力: これらの数値が $\mathfrak{N} \models \varphi$ かどうか。

1. $\varphi$ がアトミックの場合、$\mathbb{N}$ の 2 つの項の値を計算して比較します。
2. $\varphi$が$\neg \varphi_1$または$(\varphi_1 \circ \varphi_2)$の場合、部分を決めて答えを組み合わせます
3. $\varphi$ が $\forall x < t \; \psi$ または $\exists x < t \; \psi$ の場合、$t$ の値 $m$ を計算し、$x = 0, 1, \dots, m - 1$ で $\psi$ を順番に決定します。答えを決める最初の $x$ で停止します
:::

example/F2/arith の関数 `Sat` がアルゴリズムを実行します。そのステップ 3 には次のように書かれています。

```go file=examples/F2/arith/delta0.go region=bounded
t, body, ok := bound(f)
if !ok {
    return false, fmt.Errorf("arith: the quantifier %s%s is not bounded", map[fol.Kind]string{fol.All: "∀", fol.Ex: "∃"}[f.Kind], f.Var)
}
n := Value(t, s) // the bound, computed before x changes
old, had := s[f.Var]
defer func() {
    if had {
        s[f.Var] = old
    } else {
        delete(s, f.Var)
    }
}()
for a := uint64(0); a < n; a++ {
    s[f.Var] = a
    v, err := Sat(body, s)
    if err != nil {
        return false, err
    }
    if v == (f.Kind == fol.Ex) { // a witness for ∃, or a counterexample for ∀
        return v, nil
    }
}
return f.Kind == fol.All, nil
```

テストでは、「偶数」、「素数」、「二乗」の式、および 4 つのネストされた有界量化子を含む 1 つの式について、直接計算に対して `Sat` をチェックします。無制限の量化子を含む式は、一般に有限検索では決定されないため、拒否されます。

::: check chk:pa-proves
1. @prop:pa-add-commutative のパート 1 で $0 + x = x$ を証明する帰納公理はどれですか?その式とパラメータに名前を付けます。
2. 「$x$ は $2$ の累乗である」という有界式を作成します。つまり、$x$ の $1$ 以外の各約数は偶数であり、$x \neq 0$ です。
3. $\forall x \, \exists y < S(x) \; (x = y + y \vee x = S(y + y))$ は有界数式ですか? $\mathfrak{N}$では本当ですか？ $\mathsf{PA}$はそれを証明しますか？
:::
