---
title: 演習
---

::: exercise exr:pc-compute-mod {level=1}
1. 1234 の余りと、$-1234$ のモジュロ 9 とモジュロ 11 の余りを求めます。
2. $0 \leq x < 13$ および $5x \equiv 3 \pmod{13}$ を含むすべての $x$ を検索します。 13 を法とする 5 の逆数を使用します。
3. $6x \equiv 4 \pmod{9}$ には解決策がないことを証明してください。
4. $2^{50} \bmod 7$ は、$2^3 \equiv 1$ を使用する方法と @alg:modpow を使用する 2 つの方法で検索します。
:::

::: exercise exr:pc-last-digits {level=1}
1. $7^{2026}$ と $2^{2026}$ の最後の桁を見つけます。
2. $3^{100}$ が 2 桁の 01 で終わることを証明します。100 を法として処理し、$3^{10} = 59049$ から開始します。
3. $2^{2026} + 1$ は 5 で割り切れますか? 3時までに？
:::

::: exercise exr:pc-factor {level=1}
1. 2310、4096、9999 の素因数分解を求めます。
2. @prop:pc-divisors を使用して、それぞれの正の約数を数えます。
3. 因数分解から $\gcd(2310, 9999)$ と $\operatorname{lcm}(2310, 9999)$ を求め、Euclid のアルゴリズムで gcd を確認します。
:::

::: exercise exr:pc-sieve-hand {level=1}
100 から 150 までの数字を手でエラトステネスのふるいにかけます。どの素数で取り消し線を引く必要がありますか。また、なぜそれだけで十分なのでしょうか?見つけた素数をリストします。範囲内で初めて 11 で取り消し線が引かれるのはどの数字ですか?
:::

::: exercise exr:pc-n5-n {level=2}
1. 各整数 $n$ について、$n^5 \equiv n \pmod{2}$、$\pmod{3}$、$\pmod{5}$ であることを証明します。
2. 各整数 $n$ に対して $30 \mid n^5 - n$ と結論付けます。
3. $42 \mid n^7 - n$と同じように証明してください。
:::

::: exercise exr:pc-4k3 {level=2}
1. $4k + 1$ の形式の数値の積が $4k + 1$ の形式になることを証明します。
2. $4k + 3$ という形式の素数が無限に存在することを証明します。このような素数 $p_1, \dots, p_r$ が与えられた場合、$N = 4 p_1 \cdots p_r - 1$ を見てください。
3. 同じ考えが $4k + 1$ 形式の素数に対して失敗するのはなぜですか?
:::

::: exercise exr:pc-div-tests {level=2}
$n$ に 10 進数の $d_k \dots d_1 d_0$ を指定します。

1. $n \equiv d_k + \dots + d_1 + d_0 \pmod{3}$ であることを証明し、3 で割り切れるかどうかのテストを述べてください。
2. $n \equiv d_0 - d_1 + d_2 - \dots + (-1)^k d_k \pmod{11}$ を証明し、11 で割り切れるかどうかのテストを述べます。
3. 918082 のテストを使用します。これは 3、9、11 で割り切れますか?
:::

::: exercise exr:pc-lean-euclid {level=2 lean=true}
これは、Leanでの @thm:infinitely-many-primes の Euclid の証明です。2 つのギャップがあります。各 $n$ について、素数 $p > n$、つまり $n! + 1$ の最小素因数 `(n.factorial + 1).minFac` を見つけます。

```lean
theorem exists_prime_gt (n : ℕ) : ∃ p, n < p ∧ p.Prime := by
  have hp : (n.factorial + 1).minFac.Prime := by
    sorry
  refine ⟨(n.factorial + 1).minFac, ?_, hp⟩
  by_contra h
  push_neg at h
  -- now h : (n.factorial + 1).minFac ≤ n
  sorry
```

1. 最初のギャップを `Nat.minFac_prime : n ≠ 1 → n.minFac.Prime` で埋めます。 `Nat.factorial_pos n` および `omega` に続く $n! + 1 \neq 1$ が必要です。
2. 2番目のギャップを埋めます。 Mathlib には `Nat.Prime.dvd_factorial : p.Prime → (p ∣ n ! ↔ p ≤ n)`、`Nat.minFac_dvd n : n.minFac ∣ n`、`Nat.dvd_add_right : k ∣ m → (k ∣ m + n ↔ k ∣ n)` があります。素数が 1 を割ることを示し、`hp.one_lt` から矛盾を取得します。
3. Lean証明の各ステップを @sec:infinitely-many-primes の証明の文として記述します。
:::

::: exercise exr:pc-rsa-compute {level=2 compute=true}
@sec:rsa の Go パッケージを $p = 101$、$q = 113$、および $e = 3$ とともに使用します。

1. $n$、$\varphi(n)$、$d$ を見つけます。
2. 復号化によってすべてのメッセージ $0 \leq m < n$ の暗号化が元に戻されることを確認します。
3. 暗号化によって隠蔽されない $m^e \bmod n = m$ のメッセージをカウントします。 0、1、$n - 1$ が常にその中にある理由を説明してください。
4. 同じ素数で $e = 5$ を試してください。何がうまくいかないのか、そしてその理由は何ですか?
:::

::: exercise exr:pc-sqrt-irrational {level=2}
1. $p$ を素数とする。 $a^2 = p b^2$ の両側の因数 $p$ を数えることによって、$\sqrt{p}$ が無理数であることを証明します。
2. 完全二乗ではない各自然数 $n$ に対して $\sqrt{n}$ が無理数であることを証明します。
3. $\sqrt[3]{2}$ が非合理的であることを証明します。
:::

::: exercise exr:pc-wilson {level=3}
$p$ を素数とする。ウィルソンの定理 $(p - 1)! \equiv -1 \pmod{p}$ を証明します。

1. $p = 2, 3, 5, 7$を確認してください。
2. $a \equiv 1$と$a \equiv -1$についてのみ$a^2 \equiv 1 \pmod{p}$であることを証明してください。
3. それぞれの $2, 3, \dots, p - 2$ とその逆モジュロ $p$ をペアにして、証明を完了します。
4. 逆を証明します。$n \geq 2$ と $(n - 1)! \equiv -1 \pmod{n}$ の場合、$n$ は素数です。
:::

::: exercise exr:pc-divisor-count {level=3}
$n = p_1^{a_1} \cdots p_r^{a_r}$ とし、$\tau(n)$ を $n$ の正の約数の数とし、$\sigma(n)$ をそれらの合計とします。

1. $\tau(n) = (a_1 + 1) \cdots (a_r + 1)$ を証明してください。
2. $n$ が完全な正方形である場合に限り、$\tau(n)$ が奇数であることを証明します。各約数 $d$ と $n / d$ を組み合わせる 2 番目の証明を与えます。
3. $\sigma(n) = \prod_i (1 + p_i + \dots + p_i^{a_i})$ を証明し、$\sigma(28)$ を計算します。
4. $\tau(n) = 12$ で最小の $n$ を見つけます。
:::

::: exercise exr:pc-necklace-proof {level=3}
@sec:fermat-eulerから$a^p \equiv a \pmod{p}$の計数証明を書き出します。文字列は色のリスト $(c_0, \dots, c_{p-1})$ で、その $k$ による回転は $(c_k, c_{k+1}, \dots, c_{k-1})$ で、インデックスは $p$ を法とします。

1. 「一方の文字列は他方の文字列の回転である」という関係が同値関係であることを証明します。
2. $0 < k < p$ を使用した $k$ による回転では、文字列は同じままになります。 $1$ による回転でも同じままになるため、文字列が 1 色を使用することを証明します。 $k$ の逆モジュロ $p$ を使用します。
3. 2 色以上の文字列の各クラスが正確に $p$ 文字列を持つと結論付け、証明を終了します。
4. $p$ が素数であるという証明はどこで使用されますか? 2 回転だけで 4 つのビーズの文字列を見つけます。
:::

::: exercise exr:pc-lean-congr {level=3 lean=true}
この本は独自の合同式を定義し、それを Mathlib の `Int.ModEq` (`a ≡ b [ZMOD n]` と書かれたもの) に接続します。

```lean
def Congr (n a b : ℤ) : Prop := n ∣ b - a

theorem congr_iff_modEq (n a b : ℤ) : Congr n a b ↔ a ≡ b [ZMOD n] := by
  sorry

theorem Congr.add {n a b c d : ℤ} (h1 : Congr n a b) (h2 : Congr n c d) :
    Congr n (a + c) (b + d) := by
  sorry

theorem Congr.mul {n a b c d : ℤ} (h1 : Congr n a b) (h2 : Congr n c d) :
    Congr n (a * c) (b * d) := by
  sorry
```

1. `congr_iff_modEq` を `Int.modEq_iff_dvd : a ≡ b [ZMOD n] ↔ n ∣ b - a` で証明します。
2. `Congr.add`を証明してください。 `obtain ⟨k, hk⟩ := h1`で目撃者をバラバラにし、`linear_combination`でゴールを閉じます。
3. 同様に`Congr.mul`を証明します。どの証人が必要ですか? @prop:pc-congruence-arithmeticの証明と比較してください。
:::

::: exercise exr:pc-phi-formula {level=3}
1. $\varphi(n) = n \prod_{p \mid n} (1 - 1/p)$ を証明します。積は $n$ を割る素数を超えます。
2. $\varphi(n) = 4$ ですべての $n$ を検索します。
3. 各 $n \geq 3$ について $\varphi(n)$ が偶数であることを証明します。
4. $\sum_{d \mid 12} \varphi(d) = 12$ を確認します。ここで、$d$ は 12 の正の約数を超えます。これを説明するには、分数 $1/12, 2/12, \dots, 12/12$ を分母の最小値で並べ替えます。
:::

::: exercise exr:pc-zagier {level=4 source=zagier1990}
$p = 4k + 1$ を素数とする。この演習は、Zagier の議論により、いくつかの自然数 $x$ および $y$ について $p = x^2 + y^2$ であることを証明します。しましょう
$$ S = \{ (x, y, z) \in \mathbb{N}^3 : x, y, z \geq 1, \; x^2 + 4yz = p \} . $$

1. $S$ が有限であることを証明します。
2. $S$ で $f$ を定義します。
$$ f(x, y, z) = \begin{cases} (x + 2z, \, z, \, y - x - z) & \text{if } x < y - z, \\ (2y - x, \, y, \, x - y + z) & \text{if } y - z < x < 2y, \\ (x - 2y, \, x - y + z, \, y) & \text{if } x > 2y. \end{cases} $$
3 つのケースが $S$ をカバーしていること、$f$ が $S$ を $S$ にマップしていること、および各 $s \in S$ の $f(f(s)) = s$ を証明します。
3. $f$ には $(1, 1, k)$ という固定点が 1 つだけあることを証明します。
4. インボリューションは、修正されないポイントをペアにします。 $S$ には奇数の要素があると結論付けます。
5. インボリューション $g(x, y, z) = (x, z, y)$ を使用して $y = z$ の点を見つけ、証明を終了します。
6. $p = 13$ と $p = 29$ の点を見つけます。
:::

## それについて話してください

- ユークリッドは素数が無限に存在することを証明しましたが、次の素数を見つける方法は証明しませんでした。何かが存在するという証明は、それを見つける証明よりも役に立たないのでしょうか?
- $n$ を法とする整数には、独自の加算と乗算があります。 $\mathbb{Z}_7$ はどのような点で $\mathbb{Q}$ と似ており、どのような点で $\mathbb{Z}_{10}$ とは異なりますか?
- RSA が安全なのは、ファクタリングが難しい場合にのみであり、それを誰も証明していません。信念に基づいたシステムを信頼すべきでしょうか?誰かが素早い因数分解の方法を見つけたら何が変わるでしょうか?
- 数論は長い間、数学の最も純粋な部分であり、何の役にも立たないと考えられていました。現在、フェルマーの定理は各電話機で実行されています。このことから、どの数学を勉強すべきかがわかりますか?
